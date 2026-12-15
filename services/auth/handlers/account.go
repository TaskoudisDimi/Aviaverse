package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v81/subscription"
)

// DeleteAccount permanently deletes the caller's own account: their study
// activity (exams, progress, AI chat history, reviews) is removed outright,
// and any active recurring Stripe subscription is canceled immediately so
// they aren't billed again after the account is gone.
//
// The users row itself is anonymized rather than hard-deleted, because
// payment_transactions references it and that ledger has to survive for
// accounting/tax records (see 118_payment_transactions.sql) even after the
// account owner is gone — a hard delete would cascade and destroy it.
func (h *Handler) DeleteAccount(c *gin.Context) {
	userID := c.GetString("user_id")

	var isAdmin bool
	if err := h.db.QueryRow(`SELECT is_admin FROM users WHERE id = $1`, userID).Scan(&isAdmin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if isAdmin {
		var otherAdmins int
		h.db.QueryRow(`SELECT count(*) FROM users WHERE is_admin = true AND id != $1`, userID).Scan(&otherAdmins)
		if otherAdmins == 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "you're the only admin — promote another account to admin before deleting this one"})
			return
		}
	}

	var paymentProvider, externalID, billingMode sql.NullString
	err := h.db.QueryRow(`
		SELECT s.payment_provider, s.external_subscription_id, p.billing_mode
		FROM user_subscriptions s JOIN subscription_plans p ON p.id = s.plan_id
		WHERE s.user_id = $1 AND s.status = 'active'`, userID,
	).Scan(&paymentProvider, &externalID, &billingMode)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if err == nil && paymentProvider.String == "stripe" && billingMode.String == "recurring" && externalID.String != "" && h.billing != nil && h.billing.Enabled() {
		if _, cancelErr := subscription.Cancel(externalID.String, nil); cancelErr != nil {
			// Best-effort — a Stripe hiccup shouldn't block the user's
			// right to delete their account; billing can follow up by hand.
			log.Printf("account deletion: stripe cancel failed for user %s: %v", userID, cancelErr)
		}
	}

	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer tx.Rollback()

	for _, stmt := range []string{
		`DELETE FROM ai_sessions WHERE user_id = $1`,
		`DELETE FROM reviews WHERE user_id = $1`,
		`DELETE FROM user_subject_progress WHERE user_id = $1`,
		`DELETE FROM exams WHERE user_id = $1`,
		`UPDATE user_subscriptions SET status = 'canceled' WHERE user_id = $1 AND status = 'active'`,
	} {
		if _, err := tx.Exec(stmt, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
	}

	if _, err := tx.Exec(`
		UPDATE users SET
			email = 'deleted-' || id || '@deleted.vjet-academy.academy',
			full_name = 'Deleted user',
			password_hash = '',
			google_id = NULL,
			stripe_customer_id = NULL
		WHERE id = $1`, userID,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "account deleted"})
}
