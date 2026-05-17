// Package stripe provides a reusable Stripe payment gateway client.
// Following the navigator-services pattern of placing external service
// clients in the pkg/ directory for cross-module reuse.
package stripe

import (
	"context"
	"fmt"

	stripego "github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
	"github.com/stripe/stripe-go/v81/refund"
)

// Client wraps the Stripe SDK to provide a clean interface for payment operations.
type Client struct {
	apiKey string
}

// Config holds the Stripe client configuration.
type Config struct {
	APIKey string
}

// New creates a new Stripe Client with the provided configuration.
func New(cfg Config) *Client {
	return &Client{
		apiKey: cfg.APIKey,
	}
}

// IsConfigured returns true if the Stripe API key is set.
func (c *Client) IsConfigured() bool {
	return c.apiKey != ""
}

// CreatePaymentIntent creates a Stripe PaymentIntent and returns its ID as the provider reference.
// Amount is in the base currency unit (e.g., dollars), and it is converted to cents internally.
func (c *Client) CreatePaymentIntent(_ context.Context, amount float64, currency string, metadata map[string]string) (string, error) {
	if !c.IsConfigured() {
		return "", fmt.Errorf("stripe: API key is not configured")
	}

	stripego.Key = c.apiKey

	params := &stripego.PaymentIntentParams{
		Amount:   stripego.Int64(int64(amount * 100)), // Stripe uses cents
		Currency: stripego.String(currency),
		Metadata: metadata,
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", fmt.Errorf("stripe: failed to create payment intent: %w", err)
	}

	return pi.ID, nil
}

// CreateRefund creates a Stripe refund for a given PaymentIntent.
// Amount is in the base currency unit (e.g., dollars), converted to cents internally.
func (c *Client) CreateRefund(_ context.Context, paymentIntentID string, amount float64) (string, error) {
	if !c.IsConfigured() {
		return "", fmt.Errorf("stripe: API key is not configured")
	}

	stripego.Key = c.apiKey

	params := &stripego.RefundParams{
		PaymentIntent: stripego.String(paymentIntentID),
		Amount:        stripego.Int64(int64(amount * 100)),
	}

	r, err := refund.New(params)
	if err != nil {
		return "", fmt.Errorf("stripe: failed to create refund: %w", err)
	}

	return r.ID, nil
}
