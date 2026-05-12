// Package model defines the Order domain entity, state transitions, and DTOs.
package model

import (
	"time"

	"github.com/ecommerce/backend/internal/common/types"
)

// Order is the core order entity.
type Order struct {
	ID              uint        `gorm:"primaryKey;autoIncrement"     json:"id"`
	UserID          uint        `gorm:"not null;index"               json:"user_id"`
	Status          string      `gorm:"not null;default:'PENDING'"   json:"status"`
	TotalAmount     float64     `gorm:"not null;type:decimal(14,2)"  json:"total_amount"`
	DiscountAmount  float64     `gorm:"type:decimal(14,2);default:0" json:"discount_amount"`
	ShippingAmount  float64     `gorm:"type:decimal(14,2);default:0" json:"shipping_amount"`
	TaxAmount       float64     `gorm:"type:decimal(14,2);default:0" json:"tax_amount"`
	Currency        string      `gorm:"not null;default:'USD'"       json:"currency"`
	ShippingAddr    string      `gorm:"type:text;not null"           json:"shipping_address"`
	Notes           string      `gorm:"type:text;default:''"         json:"notes"`
	TrackingNumber  string      `gorm:"default:''"                   json:"tracking_number"`
	CreatedAt       time.Time   `                                    json:"created_at"`
	UpdatedAt       time.Time   `                                    json:"updated_at"`

	Items       []OrderItem       `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	StatusHistory []OrderStatusHistory `gorm:"foreignKey:OrderID" json:"status_history,omitempty"`
}

func (Order) TableName() string { return "orders" }

// OrderItem is one line in an order.
type OrderItem struct {
	ID        uint    `gorm:"primaryKey;autoIncrement"     json:"id"`
	OrderID   uint    `gorm:"not null;index"               json:"order_id"`
	ProductID uint    `gorm:"not null"                     json:"product_id"`
	Name      string  `gorm:"not null"                     json:"name"`
	SKU       string  `gorm:"not null"                     json:"sku"`
	Quantity  int     `gorm:"not null"                     json:"quantity"`
	UnitPrice float64 `gorm:"not null;type:decimal(12,2)"  json:"unit_price"`
	Subtotal  float64 `gorm:"not null;type:decimal(14,2)"  json:"subtotal"`
}

func (OrderItem) TableName() string { return "order_items" }

// OrderStatusHistory records every state transition for audit purposes.
type OrderStatusHistory struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     uint      `gorm:"not null;index"           json:"order_id"`
	FromStatus  string    `gorm:"not null"                 json:"from_status"`
	ToStatus    string    `gorm:"not null"                 json:"to_status"`
	Reason      string    `gorm:"type:text;default:''"     json:"reason"`
	ChangedByID uint      `gorm:"not null"                 json:"changed_by_id"`
	CreatedAt   time.Time `                                json:"created_at"`
}

func (OrderStatusHistory) TableName() string { return "order_status_history" }

// DTOs

type CreateOrderRequest struct {
	ShippingAddress string           `json:"shipping_address" binding:"required"`
	Items           []CreateOrderItem `json:"items"           binding:"required,min=1,dive"`
	Notes           string           `json:"notes"`
	Currency        string           `json:"currency"`
}

type CreateOrderItem struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity"   binding:"required,gt=0"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

type OrderResponse struct {
	ID             uint                `json:"id"`
	UserID         uint                `json:"user_id"`
	Status         string              `json:"status"`
	TotalAmount    float64             `json:"total_amount"`
	DiscountAmount float64             `json:"discount_amount"`
	ShippingAmount float64             `json:"shipping_amount"`
	TaxAmount      float64             `json:"tax_amount"`
	Currency       string              `json:"currency"`
	ShippingAddr   string              `json:"shipping_address"`
	Notes          string              `json:"notes"`
	TrackingNumber string              `json:"tracking_number"`
	Items          []OrderItemResponse `json:"items"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type OrderItemResponse struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	SKU       string  `json:"sku"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

type ListOrdersQuery struct {
	PageToken *string `form:"page_token"`
	PageSize  *int    `form:"page_size"`
	SortField *string `form:"sort_field"`
	SortOrder *string `form:"sort_order"`
	Status    *string `form:"status"`
	UserID    *uint   `form:"user_id"`
}

// ValidTransitions defines the allowed state machine edges.
// Key = current status, Value = set of allowed next statuses.
var ValidTransitions = map[types.OrderStatus][]types.OrderStatus{
	types.OrderStatusPending:    {types.OrderStatusConfirmed, types.OrderStatusCancelled},
	types.OrderStatusConfirmed:  {types.OrderStatusProcessing, types.OrderStatusCancelled},
	types.OrderStatusProcessing: {types.OrderStatusShipped, types.OrderStatusCancelled},
	types.OrderStatusShipped:    {types.OrderStatusDelivered},
	types.OrderStatusDelivered:  {types.OrderStatusRefunded},
	types.OrderStatusCancelled:  {},
	types.OrderStatusRefunded:   {},
}

// CanTransition returns true if transitioning from -> to is a valid edge.
func CanTransition(from, to types.OrderStatus) bool {
	allowed, ok := ValidTransitions[from]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}
