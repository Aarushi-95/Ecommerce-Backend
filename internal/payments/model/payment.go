// Package model defines the Payment domain entity and DTOs.
package model

import "time"

// Payment records a payment attempt against an order.
type Payment struct {
	ID              uint      `gorm:"primaryKey;autoIncrement"       json:"id"`
	OrderID         uint      `gorm:"not null;index"                 json:"order_id"`
	UserID          uint      `gorm:"not null;index"                 json:"user_id"`
	Amount          float64   `gorm:"not null;type:decimal(14,2)"    json:"amount"`
	Currency        string    `gorm:"not null;default:'USD'"         json:"currency"`
	Status          string    `gorm:"not null;default:'PENDING'"     json:"status"`
	Provider        string    `gorm:"not null"                       json:"provider"` // e.g. "stripe", "paypal"
	ProviderRef     string    `gorm:"uniqueIndex;default:''"         json:"provider_ref"` // gateway txn ID
	Method          string    `gorm:"not null;default:'card'"        json:"method"`
	FailureReason   string    `gorm:"default:''"                     json:"failure_reason"`
	RefundedAmount  float64   `gorm:"type:decimal(14,2);default:0"   json:"refunded_amount"`
	Metadata        string    `gorm:"type:text;default:''"           json:"metadata"` // JSON blob
	CreatedAt       time.Time `                                      json:"created_at"`
	UpdatedAt       time.Time `                                      json:"updated_at"`
}

func (Payment) TableName() string { return "payments" }

// DTOs

type InitiatePaymentRequest struct {
	OrderID  uint   `json:"order_id"`
	Provider string `json:"provider"`
	Method   string `json:"method"`
	Currency string `json:"currency"`
}

type ConfirmPaymentRequest struct {
	ProviderRef string `json:"provider_ref"`
	Status      string `json:"status"`
	Reason      string `json:"reason"`
}

type RefundRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}

type PaymentResponse struct {
	ID             uint      `json:"id"`
	OrderID        uint      `json:"order_id"`
	UserID         uint      `json:"user_id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	Provider       string    `json:"provider"`
	ProviderRef    string    `json:"provider_ref"`
	Method         string    `json:"method"`
	FailureReason  string    `json:"failure_reason"`
	RefundedAmount float64   `json:"refunded_amount"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ListPaymentsQuery struct {
	PageToken *string `json:"page_token"`
	PageSize  *int    `json:"page_size"`
	SortField *string `json:"sort_field"`
	SortOrder *string `json:"sort_order"`
	OrderID   *uint   `json:"order_id"`
	Status    *string `json:"status"`
	Provider  *string `json:"provider"`
}
