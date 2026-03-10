package billing

import (
	"time"

	"github.com/google/uuid"
)

// Subscription represents a customer subscription
type Subscription struct {
	ID                   uuid.UUID  `json:"id"`
	OrgID                uuid.UUID  `json:"org_id"`
	StripeCustomerID     string     `json:"stripe_customer_id"`
	StripeSubscriptionID string     `json:"stripe_subscription_id"`
	Plan                 string     `json:"plan"`   // starter, growth, pro
	Status               string     `json:"status"` // active, canceled, past_due
	CurrentPeriodStart   time.Time  `json:"current_period_start"`
	CurrentPeriodEnd     time.Time  `json:"current_period_end"`
	CancelAt             *time.Time `json:"cancel_at"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// Usage tracks usage for billing
type Usage struct {
	OrgID       uuid.UUID `json:"org_id"`
	Month       string    `json:"month"` // YYYY-MM
	SitesCount  int       `json:"sites_count"`
	RunsCount   int       `json:"runs_count"`
	URLsCrawled int       `json:"urls_crawled"`
}

// Invoice represents a billing invoice
type Invoice struct {
	ID              uuid.UUID `json:"id"`
	OrgID           uuid.UUID `json:"org_id"`
	StripeInvoiceID string    `json:"stripe_invoice_id"`
	Amount          int       `json:"amount_cents"`
	Status          string    `json:"status"`
	InvoiceURL      string    `json:"invoice_url"`
	CreatedAt       time.Time `json:"created_at"`
}

// CreateSubscriptionRequest is the request to create a subscription
type CreateSubscriptionRequest struct {
	Plan     string `json:"plan" validate:"required,oneof=starter growth pro"`
	Interval string `json:"interval" validate:"required,oneof=monthly yearly"`
}

// CreateCheckoutRequest creates a Stripe Checkout session
type CreateCheckoutRequest struct {
	Plan       string `json:"plan" validate:"required"`
	Interval   string `json:"interval" validate:"required,oneof=monthly yearly"`
	SuccessURL string `json:"success_url" validate:"required,url"`
	CancelURL  string `json:"cancel_url" validate:"required,url"`
}

// CheckoutSessionResponse returns the checkout session URL
type CheckoutSessionResponse struct {
	SessionURL string `json:"session_url"`
}
