// Package model defines the Cart domain entity and DTOs.
package model

import (
	"time"

	productModel "github.com/ecommerce/backend/internal/products/model"
)

// Cart holds the shopping session for a user.
type Cart struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint       `gorm:"uniqueIndex;not null"     json:"user_id"`
	CreatedAt time.Time  `                                json:"created_at"`
	UpdatedAt time.Time  `                                json:"updated_at"`

	Items []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
}

func (Cart) TableName() string { return "carts" }

// CartItem is one line in the shopping cart.
type CartItem struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CartID    uint      `gorm:"not null;index"           json:"cart_id"`
	ProductID uint      `gorm:"not null"                 json:"product_id"`
	Quantity  int       `gorm:"not null;default:1"       json:"quantity"`
	UnitPrice float64   `gorm:"not null;type:decimal(12,2)" json:"unit_price"`
	CreatedAt time.Time `                                json:"created_at"`
	UpdatedAt time.Time `                                json:"updated_at"`

	Product *productModel.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (CartItem) TableName() string { return "cart_items" }

// DTOs

type AddToCartRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity"   binding:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type CartItemResponse struct {
	ID        uint    `json:"id"`
	CartID    uint    `json:"cart_id"`
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
	IsAvailable bool   `json:"is_available"`
	ProductName string `json:"product_name,omitempty"`
}

type CartResponse struct {
	ID         uint               `json:"id"`
	UserID     uint               `json:"user_id"`
	Items      []CartItemResponse `json:"items"`
	TotalItems int                `json:"total_items"`
	TotalPrice float64            `json:"total_price"`
}
