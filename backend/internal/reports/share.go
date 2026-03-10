package reports

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

// ShareManager handles shareable report links
type ShareManager struct {
	db *database.DB
}

// NewShareManager creates a new share manager
func NewShareManager(db *database.DB) *ShareManager {
	return &ShareManager{db: db}
}

// CreateShareLink creates a shareable link for a report
func (s *ShareManager) CreateShareLink(ctx context.Context, runID uuid.UUID, expiresInDays int) (string, error) {
	// Generate secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	token := base64.URLEncoding.EncodeToString(tokenBytes)

	expiresAt := time.Now().AddDate(0, 0, expiresInDays)

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO share_links (id, run_id, token, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		uuid.New(), runID, token, expiresAt, time.Now(),
	)

	return token, err
}

// ValidateShareToken validates a share token and returns the run ID
func (s *ShareManager) ValidateShareToken(ctx context.Context, token string) (uuid.UUID, error) {
	var runID uuid.UUID
	err := s.db.QueryRowContext(ctx,
		`SELECT run_id FROM share_links 
		 WHERE token = $1 AND expires_at > NOW()`,
		token,
	).Scan(&runID)

	return runID, err
}
