package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Handler struct {
	db    *sql.DB
	redis *redis.Client
}

func New(db *sql.DB, rdb *redis.Client) *Handler {
	return &Handler{db: db, redis: rdb}
}

type startExamReq struct {
	ModuleID    int    `json:"module_id" binding:"required"`
	LicenceType string `json:"licence_type" binding:"required"`
	NumQuestions int   `json:"num_questions"`
	TimeLimitMin int   `json:"time_limit_min"`
	// Mode "quick" biases question selection toward the user's weak subjects
	// in this module, for the short practice set. Anything else (including
	// empty, the default) is the official-format random draw, unchanged.
	Mode string `json:"mode"`
}

type questionOut struct {
	ID       string         `json:"id"`
	Text     string         `json:"text"`
	Options  []optionOut    `json:"options"`
	ModuleID int            `json:"module_id"`
}

type optionOut struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type examSession struct {
	ExamID      string      `json:"exam_id"`
	Questions   []questionOut `json:"questions"`
	StartedAt   time.Time   `json:"started_at"`
	EndsAt      time.Time   `json:"ends_at"`
}

// allowedModuleCodes returns the module codes this user's plan permits
// (nil = unrestricted, all modules). Mirrors the AI service's
// planMessageCap: on error/no-rows, fail open (unrestricted) rather than
// blocking exams for what's almost certainly a provisioning hiccup, since
// every account gets a subscription row on registration.
func (h *Handler) allowedModuleCodes(ctx context.Context, userID string) []string {
	var codes []string
	err := h.db.QueryRowContext(ctx, `
		SELECT COALESCE(us.custom_allowed_module_codes, sp.allowed_module_codes)
		FROM user_subscriptions us
		JOIN subscription_plans sp ON sp.id = us.plan_id
		WHERE us.user_id = $1
		  AND us.status = 'active'
		  AND (us.expires_at IS NULL OR us.expires_at > now())
		ORDER BY us.started_at DESC
		LIMIT 1`, userID).Scan(pq.Array(&codes))
	if err != nil {
		if err != sql.ErrNoRows {
			log.Printf("allowedModuleCodes lookup failed for user %s: %v", userID, err)
		}
		return nil
	}
	return codes
}

func moduleAllowed(allowed []string, code string) bool {
	if allowed == nil {
		return true
	}
	for _, c := range allowed {
		if c == code {
			return true
		}
	}
	return false
}

// weakSubjectIDs returns the subjects within this module where the user's
// historical accuracy is below 60% (and they've actually attempted at least
// one question there) — the same threshold the progress dashboard uses for
// "Areas to Review". Used only to bias the quick-practice draw; an empty
// result (new user, or nothing below threshold yet) just means no bias.
func (h *Handler) weakSubjectIDs(ctx context.Context, userID string, moduleID int) []int {
	rows, err := h.db.QueryContext(ctx, `
		SELECT sp.subject_id
		FROM user_subject_progress sp
		JOIN easa_subjects s ON s.id = sp.subject_id
		WHERE sp.user_id = $1 AND s.module_id = $2
		  AND sp.total_answers > 0
		  AND (sp.correct_answers::float / sp.total_answers) < 0.6`,
		userID, moduleID,
	)
	if err != nil {
		log.Printf("weakSubjectIDs lookup failed for user %s: %v", userID, err)
		return nil
	}
	defer rows.Close()

	ids := []int{}
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// examBankSubjectID returns the id of this module's "Exam Question Bank"
// subject, if one exists and actually has questions. Several modules were
// migrated to a single grounded question bank per module (see the
// *_exam_content.sql migrations) while their original per-subject questions
// were left in place — only because real students had already answered some
// of them, and exam_answers.question_id has no ON DELETE CASCADE, so
// removing those rows would break historical results. Restricting exam
// draws to the bank, when one exists, keeps those old ungrounded leftovers
// out of *new* exams without touching history. Modules never migrated this
// way (no bank subject yet, e.g. M16) fall back to drawing from every
// subject, unchanged.
func (h *Handler) examBankSubjectID(ctx context.Context, moduleID int) int {
	var id int
	err := h.db.QueryRowContext(ctx, `
		SELECT s.id FROM easa_subjects s
		WHERE s.module_id = $1 AND s.title = 'Exam Question Bank'
		  AND EXISTS (SELECT 1 FROM questions q WHERE q.subject_id = s.id)`,
		moduleID,
	).Scan(&id)
	if err != nil {
		return 0
	}
	return id
}

// shouldLockModule reports whether this user's current plan locks them to
// the first module they touch, as opposed to merely restricting which
// modules are allowed. Both look like a restricted (non-nil)
// allowed_module_codes array, so this needs its own flag — e.g. the free
// plan locks to 1 of its 10 eligible modules, while a fixed-set trial
// plan (like a B2-avionics preview covering exactly M13+M14) allows both
// at once with no further locking.
func (h *Handler) shouldLockModule(ctx context.Context, userID string) bool {
	var lock bool
	err := h.db.QueryRowContext(ctx, `
		SELECT sp.lock_to_first_module AND us.custom_allowed_module_codes IS NULL
		FROM user_subscriptions us
		JOIN subscription_plans sp ON sp.id = us.plan_id
		WHERE us.user_id = $1
		  AND us.status = 'active'
		  AND (us.expires_at IS NULL OR us.expires_at > now())
		ORDER BY us.started_at DESC
		LIMIT 1`, userID).Scan(&lock)
	return err == nil && lock
}

// lockModule returns the single module code this free-tier user is locked
// to — shared with the content service's study-content gate, since the
// client wants one lock covering both study and the exam simulator. The
// first module they ever request (to study OR to test) becomes that lock,
// set atomically via COALESCE so two concurrent first attempts can't race
// to different codes; later calls just report the existing lock.
func (h *Handler) lockModule(ctx context.Context, userID, moduleCode string) (string, error) {
	var locked string
	err := h.db.QueryRowContext(ctx, `
		UPDATE users
		SET locked_module_code = COALESCE(locked_module_code, $2)
		WHERE id = $1
		RETURNING locked_module_code`,
		userID, moduleCode,
	).Scan(&locked)
	return locked, err
}

// StartExam creates a new exam session and returns questions (without correct answers).
func (h *Handler) StartExam(c *gin.Context) {
	userID := c.GetString("user_id")

	var req startExamReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var moduleCode string
	if err := h.db.QueryRowContext(c.Request.Context(),
		`SELECT code FROM easa_modules WHERE id = $1 AND active = true`, req.ModuleID,
	).Scan(&moduleCode); err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "module not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	allowed := h.allowedModuleCodes(c.Request.Context(), userID)
	if !moduleAllowed(allowed, moduleCode) {
		c.JSON(http.StatusForbidden, gin.H{"error": "upgrade your plan to access this module", "code": "plan_restricted"})
		return
	}

	// Free-tier users get one module, period — whichever they study or test
	// on first gets permanently locked in across both the study content and
	// the exam simulator, until they upgrade (a plan with unrestricted
	// access reports allowed == nil, so this is skipped entirely for paid
	// users).
	if h.shouldLockModule(c.Request.Context(), userID) {
		lockedCode, err := h.lockModule(c.Request.Context(), userID, moduleCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if lockedCode != moduleCode {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "your free plan is locked to module " + lockedCode + " — upgrade to access other modules",
				"code":  "module_locked",
			})
			return
		}
	}

	limit := req.NumQuestions
	if limit <= 0 {
		limit = 20
	}
	timeLimitMin := req.TimeLimitMin
	if timeLimitMin <= 0 {
		timeLimitMin = 30
	}

	// Quick-practice sets are biased toward the user's weak subjects in this
	// module (falls back to plain random when there are none yet, e.g. a
	// first attempt); the official format is always a plain random draw.
	weakIDs := []int{}
	if req.Mode == "quick" {
		weakIDs = h.weakSubjectIDs(c.Request.Context(), userID, req.ModuleID)
	}

	var rows *sql.Rows
	var err error
	if bankID := h.examBankSubjectID(c.Request.Context(), req.ModuleID); bankID != 0 {
		// This module has a grounded "Exam Question Bank" — draw only from
		// it, not from the module's other (possibly still-ungrounded)
		// subjects. No weak-subject bias here: the bank is one subject, so
		// there's nothing to bias between.
		rows, err = h.db.QueryContext(c.Request.Context(),
			`SELECT q.id, q.text, q.options
			 FROM questions q
			 WHERE q.subject_id = $1 AND $2 = ANY(q.licence_types)
			 ORDER BY RANDOM()
			 LIMIT $3`,
			bankID, req.LicenceType, limit,
		)
	} else {
		rows, err = h.db.QueryContext(c.Request.Context(),
			`SELECT q.id, q.text, q.options
			 FROM questions q
			 JOIN easa_subjects s ON s.id = q.subject_id
			 WHERE s.module_id = $1 AND $2 = ANY(q.licence_types)
			 ORDER BY (s.id = ANY($4)) DESC, RANDOM()
			 LIMIT $3`,
			req.ModuleID, req.LicenceType, limit, pq.Array(weakIDs),
		)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	questions := []questionOut{}
	for rows.Next() {
		var q questionOut
		var optionsJSON []byte
		if err := rows.Scan(&q.ID, &q.Text, &optionsJSON); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		type rawOption struct {
			ID      string `json:"id"`
			Text    string `json:"text"`
			Correct bool   `json:"correct"`
		}
		var raw []rawOption
		if err := json.Unmarshal(optionsJSON, &raw); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		for _, o := range raw {
			q.Options = append(q.Options, optionOut{ID: o.ID, Text: o.Text})
		}
		questions = append(questions, q)
	}

	if len(questions) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no questions found for this module/licence combination"})
		return
	}

	examID := uuid.New().String()
	now := time.Now().UTC()
	endsAt := now.Add(time.Duration(timeLimitMin) * time.Minute)

	// Persist exam record
	_, err = h.db.ExecContext(c.Request.Context(),
		`INSERT INTO exams (id, user_id, module_id, licence_type, num_questions, time_limit_min, started_at, ends_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		examID, userID, req.ModuleID, req.LicenceType, len(questions), timeLimitMin, now, endsAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Cache full question data (text, options incl. correct flag) in Redis so
	// submission can both validate answers and return a complete review payload
	// without needing to re-query the DB per question.
	type cachedOption struct {
		ID      string `json:"id"`
		Text    string `json:"text"`
		Correct bool   `json:"correct"`
	}
	type cachedQuestion struct {
		Text      string         `json:"text"`
		Options   []cachedOption `json:"options"`
		CorrectID string         `json:"correct_id"`
		SubjectID int            `json:"subject_id"`
	}
	cache := map[string]cachedQuestion{}
	for _, q := range questions {
		// Re-query to get correct answer (not sent to client until after submission)
		var optionsJSON []byte
		var subjectID int
		h.db.QueryRowContext(c.Request.Context(),
			`SELECT options, subject_id FROM questions WHERE id=$1`, q.ID,
		).Scan(&optionsJSON, &subjectID)

		var opts []cachedOption
		json.Unmarshal(optionsJSON, &opts)
		correctID := ""
		for _, o := range opts {
			if o.Correct {
				correctID = o.ID
				break
			}
		}
		cache[q.ID] = cachedQuestion{Text: q.Text, Options: opts, CorrectID: correctID, SubjectID: subjectID}
	}
	cacheBytes, _ := json.Marshal(cache)
	h.redis.Set(context.Background(), "exam:"+examID, cacheBytes, time.Duration(timeLimitMin+5)*time.Minute)

	c.JSON(http.StatusOK, examSession{
		ExamID:    examID,
		Questions: questions,
		StartedAt: now,
		EndsAt:    endsAt,
	})
}

type submitReq struct {
	ExamID  string            `json:"exam_id" binding:"required"`
	Answers map[string]string `json:"answers" binding:"required"` // question_id -> option_id
}

type examResult struct {
	ExamID        string          `json:"exam_id"`
	Score         int             `json:"score"`
	TotalQuestions int            `json:"total_questions"`
	Percentage    float64         `json:"percentage"`
	PassFail      string          `json:"pass_fail"`
	Details       []answerDetail  `json:"details"`
}

type resultOption struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	Correct bool   `json:"correct"`
}

type answerDetail struct {
	QuestionID   string         `json:"question_id"`
	QuestionText string         `json:"question_text"`
	Options      []resultOption `json:"options"`
	SelectedID   string         `json:"selected_id"`
	CorrectID    string         `json:"correct_id"`
	IsCorrect    bool           `json:"is_correct"`
	Explanation  *string        `json:"explanation"`
}

// SubmitExam grades the submitted answers and stores results.
func (h *Handler) SubmitExam(c *gin.Context) {
	userID := c.GetString("user_id")

	var req submitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check exam belongs to user and is not already completed
	var dbUserID string
	var completedAt sql.NullTime
	err := h.db.QueryRowContext(c.Request.Context(),
		`SELECT user_id, completed_at FROM exams WHERE id=$1`, req.ExamID,
	).Scan(&dbUserID, &completedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "exam not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if dbUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	if completedAt.Valid {
		c.JSON(http.StatusConflict, gin.H{"error": "exam already submitted"})
		return
	}

	// Load correct answers from Redis
	cacheBytes, err := h.redis.Get(context.Background(), "exam:"+req.ExamID).Bytes()
	if err != nil {
		c.JSON(http.StatusGone, gin.H{"error": "exam session expired"})
		return
	}
	type cachedOption struct {
		ID      string `json:"id"`
		Text    string `json:"text"`
		Correct bool   `json:"correct"`
	}
	type cachedQuestion struct {
		Text      string         `json:"text"`
		Options   []cachedOption `json:"options"`
		CorrectID string         `json:"correct_id"`
		SubjectID int            `json:"subject_id"`
	}
	cache := map[string]cachedQuestion{}
	json.Unmarshal(cacheBytes, &cache)

	score := 0
	details := []answerDetail{}
	subjectScores := map[int][2]int{} // subject_id -> [correct, total]

	for qID, cached := range cache {
		selectedID := req.Answers[qID]
		isCorrect := selectedID == cached.CorrectID
		if isCorrect {
			score++
		}
		options := make([]resultOption, len(cached.Options))
		for i, o := range cached.Options {
			options[i] = resultOption{ID: o.ID, Text: o.Text, Correct: o.Correct}
		}
		details = append(details, answerDetail{
			QuestionID:   qID,
			QuestionText: cached.Text,
			Options:      options,
			SelectedID:   selectedID,
			CorrectID:    cached.CorrectID,
			IsCorrect:    isCorrect,
		})
		prev := subjectScores[cached.SubjectID]
		correct := prev[0]
		total := prev[1] + 1
		if isCorrect {
			correct++
		}
		subjectScores[cached.SubjectID] = [2]int{correct, total}
	}

	total := len(cache)
	pct := 0.0
	if total > 0 {
		pct = float64(score) / float64(total) * 100
	}
	passFail := "FAIL"
	if pct >= 75 {
		passFail = "PASS"
	}

	now := time.Now().UTC()

	// Store answers and mark exam complete in a transaction
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	for _, d := range details {
		tx.ExecContext(c.Request.Context(),
			`INSERT INTO exam_answers (exam_id, question_id, selected_option_id, is_correct)
			 VALUES ($1, $2, $3, $4)`,
			req.ExamID, d.QuestionID, d.SelectedID, d.IsCorrect,
		)
	}

	tx.ExecContext(c.Request.Context(),
		`UPDATE exams SET score=$1, total_questions=$2, percentage=$3, pass_fail=$4, completed_at=$5
		 WHERE id=$6`,
		score, total, pct, passFail, now, req.ExamID,
	)

	// Upsert subject progress
	for subjectID, scores := range subjectScores {
		tx.ExecContext(c.Request.Context(),
			`INSERT INTO user_subject_progress (user_id, subject_id, correct_answers, total_answers, last_studied_at)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (user_id, subject_id) DO UPDATE SET
			   correct_answers = user_subject_progress.correct_answers + EXCLUDED.correct_answers,
			   total_answers   = user_subject_progress.total_answers + EXCLUDED.total_answers,
			   last_studied_at = EXCLUDED.last_studied_at`,
			userID, subjectID, scores[0], scores[1], now,
		)
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.redis.Del(context.Background(), "exam:"+req.ExamID)

	c.JSON(http.StatusOK, examResult{
		ExamID:         req.ExamID,
		Score:          score,
		TotalQuestions: total,
		Percentage:     pct,
		PassFail:       passFail,
		Details:        details,
	})
}

// GetExamResult returns a previously completed exam result.
func (h *Handler) GetExamResult(c *gin.Context) {
	userID := c.GetString("user_id")
	examID := c.Param("id")

	type dbExam struct {
		Score          int
		TotalQuestions int
		Percentage     float64
		PassFail       string
		CompletedAt    sql.NullTime
	}
	var e dbExam
	err := h.db.QueryRowContext(c.Request.Context(),
		`SELECT score, total_questions, percentage, pass_fail, completed_at
		 FROM exams WHERE id=$1 AND user_id=$2`,
		examID, userID,
	).Scan(&e.Score, &e.TotalQuestions, &e.Percentage, &e.PassFail, &e.CompletedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "exam not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !e.CompletedAt.Valid {
		c.JSON(http.StatusConflict, gin.H{"error": "exam not yet completed"})
		return
	}

	rows, err := h.db.QueryContext(c.Request.Context(),
		`SELECT ea.question_id, q.text, q.options, ea.selected_option_id, ea.is_correct, q.explanation
		 FROM exam_answers ea
		 JOIN questions q ON q.id = ea.question_id
		 WHERE ea.exam_id=$1`, examID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	details := []answerDetail{}
	for rows.Next() {
		var d answerDetail
		var optionsJSON []byte
		if err := rows.Scan(&d.QuestionID, &d.QuestionText, &optionsJSON, &d.SelectedID, &d.IsCorrect, &d.Explanation); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		var opts []resultOption
		json.Unmarshal(optionsJSON, &opts)
		d.Options = opts
		for _, o := range opts {
			if o.Correct {
				d.CorrectID = o.ID
				break
			}
		}
		details = append(details, d)
	}

	c.JSON(http.StatusOK, examResult{
		ExamID:         examID,
		Score:          e.Score,
		TotalQuestions: e.TotalQuestions,
		Percentage:     e.Percentage,
		PassFail:       e.PassFail,
		Details:        details,
	})
}

// ListExams returns the exam history for the authenticated user.
func (h *Handler) ListExams(c *gin.Context) {
	userID := c.GetString("user_id")

	rows, err := h.db.QueryContext(c.Request.Context(),
		`SELECT e.id, m.code, m.title, e.licence_type, e.score, e.total_questions,
		        e.percentage, e.pass_fail, e.started_at, e.completed_at
		 FROM exams e
		 JOIN easa_modules m ON m.id = e.module_id
		 WHERE e.user_id = $1
		 ORDER BY e.started_at DESC
		 LIMIT 50`,
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type examSummary struct {
		ID             string       `json:"id"`
		ModuleCode     string       `json:"module_code"`
		ModuleTitle    string       `json:"module_title"`
		LicenceType    string       `json:"licence_type"`
		Score          int          `json:"score"`
		TotalQuestions int          `json:"total_questions"`
		Percentage     float64      `json:"percentage"`
		PassFail       string       `json:"pass_fail"`
		StartedAt      time.Time    `json:"started_at"`
		CompletedAt    *time.Time   `json:"completed_at"`
	}

	exams := []examSummary{}
	for rows.Next() {
		var ex examSummary
		var completedAt sql.NullTime
		if err := rows.Scan(
			&ex.ID, &ex.ModuleCode, &ex.ModuleTitle, &ex.LicenceType,
			&ex.Score, &ex.TotalQuestions, &ex.Percentage, &ex.PassFail,
			&ex.StartedAt, &completedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if completedAt.Valid {
			t := completedAt.Time
			ex.CompletedAt = &t
		}
		exams = append(exams, ex)
	}
	c.JSON(http.StatusOK, exams)
}
