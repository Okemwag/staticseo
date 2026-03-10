package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/config"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/subscription"
	"go.uber.org/zap"
)

type Service struct {
	repo   *Repository
	logger *zap.Logger
	config *config.Config
}

func NewService(repo *Repository, cfg *config.Config, logger *zap.Logger) *Service {
	stripe.Key = cfg.Stripe.SecretKey
	return &Service{
		repo:   repo,
		logger: logger,
		config: cfg,
	}
}

// CreateCheckoutSession creates a Stripe Checkout session
func (s *Service) CreateCheckoutSession(ctx context.Context, orgID uuid.UUID, req *CreateCheckoutRequest) (string, error) {
	plan, exists := GetPlan(req.Plan)
	if !exists {
		return "", fmt.Errorf("invalid plan: %s", req.Plan)
	}

	price := plan.MonthlyPriceUSD
	if req.Interval == "yearly" {
		price = plan.YearlyPriceUSD
	}

	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("usd"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String(plan.Name),
					},
					UnitAmount: stripe.Int64(int64(price)),
					Recurring: &stripe.CheckoutSessionLineItemPriceDataRecurringParams{
						Interval: stripe.String(req.Interval),
					},
				},
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String(req.SuccessURL),
		CancelURL:  stripe.String(req.CancelURL),
		Metadata: map[string]string{
			"org_id": orgID.String(),
			"plan":   req.Plan,
		},
		SubscriptionData: &stripe.CheckoutSessionSubscriptionDataParams{},
	}
	params.SubscriptionData.AddMetadata("org_id", orgID.String())
	params.SubscriptionData.AddMetadata("plan", req.Plan)

	sess, err := session.New(params)
	if err != nil {
		return "", err
	}

	return sess.URL, nil
}

// HandleSubscriptionCreated handles subscription.created webhook
func (s *Service) HandleSubscriptionCreated(ctx context.Context, stripeSubID, stripeCustomerID string, metadata map[string]string) error {
	orgID, err := uuid.Parse(metadata["org_id"])
	if err != nil {
		return err
	}

	plan := metadata["plan"]

	// Get Stripe subscription details
	sub, err := subscription.Get(stripeSubID, nil)
	if err != nil {
		return err
	}

	// Create subscription record
	now := time.Now()
	dbSub := &Subscription{
		ID:                   uuid.New(),
		OrgID:                orgID,
		StripeCustomerID:     stripeCustomerID,
		StripeSubscriptionID: stripeSubID,
		Plan:                 plan,
		Status:               string(sub.Status),
		CurrentPeriodStart:   time.Unix(sub.CurrentPeriodStart, 0),
		CurrentPeriodEnd:     time.Unix(sub.CurrentPeriodEnd, 0),
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	return s.repo.CreateSubscription(ctx, dbSub)
}

// HandleSubscriptionUpdated handles subscription.updated webhook
func (s *Service) HandleSubscriptionUpdated(ctx context.Context, stripeSubID string) error {
	// Get subscription from DB
	dbSub, err := s.repo.GetSubscriptionByStripeID(ctx, stripeSubID)
	if err != nil || dbSub == nil {
		return err
	}

	// Get latest from Stripe
	sub, err := subscription.Get(stripeSubID, nil)
	if err != nil {
		return err
	}

	// Update DB
	dbSub.Status = string(sub.Status)
	dbSub.CurrentPeriodStart = time.Unix(sub.CurrentPeriodStart, 0)
	dbSub.CurrentPeriodEnd = time.Unix(sub.CurrentPeriodEnd, 0)
	if sub.CancelAt > 0 {
		cancelAt := time.Unix(sub.CancelAt, 0)
		dbSub.CancelAt = &cancelAt
	}

	return s.repo.UpdateSubscription(ctx, dbSub)
}

// GetSubscription retrieves a subscription for an org
func (s *Service) GetSubscription(ctx context.Context, orgID uuid.UUID) (*Subscription, error) {
	return s.repo.GetSubscriptionByOrg(ctx, orgID)
}

func (s *Service) GetEffectivePlan(ctx context.Context, orgID uuid.UUID) (string, error) {
	sub, err := s.repo.GetSubscriptionByOrg(ctx, orgID)
	if err != nil {
		return "", err
	}
	if sub == nil {
		return "starter", nil
	}

	switch sub.Status {
	case "active", "trialing", "past_due", "unpaid":
		if sub.Plan != "" {
			return sub.Plan, nil
		}
	}

	return "starter", nil
}

// CreatePortalSession creates a billing portal session
func (s *Service) CreatePortalSession(ctx context.Context, orgID uuid.UUID, returnURL string) (string, error) {
	sub, err := s.repo.GetSubscriptionByOrg(ctx, orgID)
	if err != nil || sub == nil {
		return "", fmt.Errorf("no subscription found")
	}

	// Stripe billing portal session would be created here
	// For now, returning a placeholder
	return s.config.App.BaseURL + "/billing", nil
}
