package auth

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUserWithOrg(ctx context.Context, user *User, org *Org) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Create org
	err = tx.QueryRowContext(ctx,
		`INSERT INTO orgs (id, name, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		org.ID, org.Name, org.CreatedAt, org.UpdatedAt,
	).Scan(&org.ID)
	if err != nil {
		return fmt.Errorf("failed to create org: %w", err)
	}

	// Create user
	user.OrgID = org.ID
	err = tx.QueryRowContext(ctx,
		`INSERT INTO users (id, org_id, email, password_hash, name, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		user.ID, user.OrgID, user.Email, user.PasswordHash, user.Name, user.CreatedAt, user.UpdatedAt,
	).Scan(&user.ID)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Add user as org owner
	_, err = tx.ExecContext(ctx,
		`INSERT INTO org_members (org_id, user_id, role, created_at) 
		 VALUES ($1, $2, $3, $4)`,
		org.ID, user.ID, "owner", time.Now(),
	)
	if err != nil {
		return fmt.Errorf("failed to create org membership: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, email, password_hash, name, email_verified_at, created_at, updated_at 
		 FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.OrgID, &user.Email, &user.PasswordHash, &user.Name,
		&user.EmailVerifiedAt, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	user := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, email, password_hash, name, email_verified_at, created_at, updated_at 
		 FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.OrgID, &user.Email, &user.PasswordHash, &user.Name,
		&user.EmailVerifiedAt, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) CreateRefreshToken(ctx context.Context, token *RefreshToken) error {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at) 
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	).Scan(&token.ID)
}

func (r *Repository) GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	token := &RefreshToken{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, expires_at, created_at 
		 FROM refresh_tokens WHERE token_hash = $1 AND expires_at > NOW()`,
		tokenHash,
	).Scan(&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt, &token.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (r *Repository) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *Repository) DeleteUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}

// CreatePasswordResetToken creates a new password reset token
func (r *Repository) CreatePasswordResetToken(ctx context.Context, token *PasswordResetToken) error {
	// Delete any existing tokens for this user first
	_, _ = r.db.ExecContext(ctx, `DELETE FROM password_reset_tokens WHERE user_id = $1`, token.UserID)

	return r.db.QueryRowContext(ctx,
		`INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, created_at) 
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	).Scan(&token.ID)
}

// GetPasswordResetToken retrieves a valid password reset token by hash
func (r *Repository) GetPasswordResetToken(ctx context.Context, tokenHash string) (*PasswordResetToken, error) {
	token := &PasswordResetToken{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, expires_at, created_at 
		 FROM password_reset_tokens WHERE token_hash = $1 AND expires_at > NOW()`,
		tokenHash,
	).Scan(&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt, &token.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return token, nil
}

// DeletePasswordResetToken deletes a password reset token
func (r *Repository) DeletePasswordResetToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM password_reset_tokens WHERE token_hash = $1`, tokenHash)
	return err
}

// UpdateUserPassword updates a user's password
func (r *Repository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`,
		passwordHash, userID,
	)
	return err
}
