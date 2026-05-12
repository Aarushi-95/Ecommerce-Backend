package service

import (
	"context"
	"fmt"

	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
)

type stripeGateway struct {
	apiKey string
}

func NewStripeGateway(apiKey string) PaymentGateway {
	return &stripeGateway{apiKey: apiKey}
}

func (g *stripeGateway) CreateTransaction(ctx context.Context, payment *model.Payment) (string, error) {
	if g.apiKey == "" {
		// If no API key, return a mock reference for development
		return fmt.Sprintf("stripe_mock_%d", payment.OrderID), nil
	}

	stripe.Key = g.apiKey

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(int64(payment.Amount * 100)), // Stripe uses cents
		Currency: stripe.String(string(payment.Currency)),
		Metadata: map[string]string{
			"order_id": fmt.Sprintf("%d", payment.OrderID),
			"user_id":  fmt.Sprintf("%d", payment.UserID),
		},
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", fmt.Errorf("stripe: failed to create payment intent: %w", err)
	}

	return pi.ID, nil
}

func (g *stripeGateway) RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error {
	// Implementation for Stripe refund would go here
	return nil
}

func (g *stripeGateway) GetProviderName() string {
	return "stripe"
}
