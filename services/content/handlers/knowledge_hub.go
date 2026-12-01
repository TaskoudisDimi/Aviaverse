package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// knowledgeHubCategories is the fixed set the client asked for — a plain
// CHECK constraint enforces this at the DB level too, so this list is just
// for validating requests with a clean error instead of a raw DB error.
var knowledgeHubCategories = map[string]bool{
	"engineering_fundamentals": true,
	"aircraft_systems":         true,
	"maintenance_insights":     true,
	"technical_articles":       true,
}

type knowledgeHubPost struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Content   string    `json:"content"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListKnowledgeHubPosts returns published posts, newest first, optionally
// filtered to one category — the public listing page.
func (h *Handler) ListKnowledgeHubPosts(c *gin.Context) {
	category := c.Query("category")
	query := `SELECT id, title, category, content, published, created_at, updated_at
	          FROM knowledge_hub_posts WHERE published = true`
	args := []interface{}{}
	if category != "" {
		query += ` AND category = $1`
		args = append(args, category)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := h.db.QueryContext(c.Request.Context(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer rows.Close()

	posts := []knowledgeHubPost{}
	for rows.Next() {
		var p knowledgeHubPost
		if err := rows.Scan(&p.ID, &p.Title, &p.Category, &p.Content, &p.Published, &p.CreatedAt, &p.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		posts = append(posts, p)
	}
	c.JSON(http.StatusOK, posts)
}

// GetKnowledgeHubPost returns one published post — the public reading view.
func (h *Handler) GetKnowledgeHubPost(c *gin.Context) {
	id := c.Param("id")
	var p knowledgeHubPost
	err := h.db.QueryRowContext(c.Request.Context(), `
		SELECT id, title, category, content, published, created_at, updated_at
		FROM knowledge_hub_posts WHERE id = $1 AND published = true`, id,
	).Scan(&p.ID, &p.Title, &p.Category, &p.Content, &p.Published, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// AdminListKnowledgeHubPosts returns every post, including unpublished
// drafts — the admin management list.
func (h *Handler) AdminListKnowledgeHubPosts(c *gin.Context) {
	rows, err := h.db.QueryContext(c.Request.Context(), `
		SELECT id, title, category, content, published, created_at, updated_at
		FROM knowledge_hub_posts ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer rows.Close()

	posts := []knowledgeHubPost{}
	for rows.Next() {
		var p knowledgeHubPost
		if err := rows.Scan(&p.ID, &p.Title, &p.Category, &p.Content, &p.Published, &p.CreatedAt, &p.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		posts = append(posts, p)
	}
	c.JSON(http.StatusOK, posts)
}

type knowledgeHubWriteReq struct {
	Title     string `json:"title" binding:"required"`
	Category  string `json:"category" binding:"required"`
	Content   string `json:"content" binding:"required"`
	Published *bool  `json:"published"`
}

func (h *Handler) AdminCreateKnowledgeHubPost(c *gin.Context) {
	var req knowledgeHubWriteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !knowledgeHubCategories[req.Category] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown category"})
		return
	}
	published := true
	if req.Published != nil {
		published = *req.Published
	}

	var id int
	err := h.db.QueryRowContext(c.Request.Context(), `
		INSERT INTO knowledge_hub_posts (title, category, content, published)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		req.Title, req.Category, req.Content, published,
	).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) AdminUpdateKnowledgeHubPost(c *gin.Context) {
	id := c.Param("id")
	var req knowledgeHubWriteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !knowledgeHubCategories[req.Category] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown category"})
		return
	}
	published := true
	if req.Published != nil {
		published = *req.Published
	}

	res, err := h.db.ExecContext(c.Request.Context(), `
		UPDATE knowledge_hub_posts SET title=$1, category=$2, content=$3, published=$4, updated_at=now()
		WHERE id=$5`,
		req.Title, req.Category, req.Content, published, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminDeleteKnowledgeHubPost(c *gin.Context) {
	id := c.Param("id")
	res, err := h.db.ExecContext(c.Request.Context(), `DELETE FROM knowledge_hub_posts WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
