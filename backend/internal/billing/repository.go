package billing

import (
	"context"
	"database/sql"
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

// CreateSubscription creates a new subscription
func (r *Repository) CreateSubscription(ctx context.Context, sub *Subscription) error {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO subscriptions (id, org_id, stripe_customer_id, stripe_subscription_id, 
		                            plan, status, current_period_start, current_period_end, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		sub.ID, sub.OrgID, sub.StripeCustomerID, sub.StripeSubscriptionID, sub.Plan,
		sub.Status, sub.CurrentPeriodStart, sub.CurrentPeriodEnd, sub.CreatedAt, sub.UpdatedAt,
	).Scan(&sub.ID)
}

// GetSubscriptionByOrg retrieves a subscription for an org
func (r *Repository) GetSubscriptionByOrg(ctx context.Context, orgID uuid.UUID) (*Subscription, error) {
	sub := &Subscription{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, stripe_customer_id, stripe_subscription_id, plan, status, 
		        current_period_start, current_period_end, cancel_at, created_at, updated_at
		 FROM subscriptions WHERE org_id = $1 ORDER BY created_at DESC LIMIT 1`,
		orgID,
	).Scan(&sub.ID, &sub.OrgID, &sub.StripeCustomerID, &sub.StripeSubscriptionID, &sub.Plan,
		&sub.Status, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.CancelAt,
		&sub.CreatedAt, &sub.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return sub, err
}

// UpdateSubscription updates a subscription
func (r *Repository) UpdateSubscription(ctx context.Context, sub *Subscription) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE subscriptions SET plan = $1, status = $2, current_period_start = $3, 
		        current_period_end = $4, cancel_at = $5, updated_at = $6
		 WHERE id = $7`,
		sub.Plan, sub.Status, sub.CurrentPeriodStart, sub.CurrentPeriodEnd,
		sub.CancelAt, time.Now(), sub.ID,
	)
	return err
}

// GetSubscriptionByStripeID retrieves a subscription by Stripe subscription ID
func (r *Repository) GetSubscriptionByStripeID(ctx context.Context, stripeSubID string) (*Subscription, error) {
	sub := &Subscription{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, stripe_customer_id, stripe_subscription_id, plan, status, 
		        current_period_start, current_period_end, cancel_at, created_at, updated_at
		 FROM subscriptions WHERE stripe_subscription_id = $1`,
		stripeSubID,
	).Scan(&sub.ID, &sub.OrgID, &sub.StripeCustomerID, &sub.StripeSubscriptionID, &sub.Plan,
		&sub.Status, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.CancelAt,
		&sub.CreatedAt, &sub.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return sub, err
}
