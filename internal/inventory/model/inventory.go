// Package model defines the Inventory domain entity and DTOs.
package model

import "time"

// Inventory tracks stock levels for each product.
type Inventory struct {
	ID                uint      `gorm:"primaryKey;autoIncrement"     json:"id"`
	ProductID         uint      `gorm:"uniqueIndex;not null"         json:"product_id"`
	QuantityOnHand    int       `gorm:"not null;default:0"           json:"quantity_on_hand"`
	QuantityReserved  int       `gorm:"not null;default:0"           json:"quantity_reserved"`
	QuantityAvailable int       `gorm:"-"                            json:"quantity_available"` // computed
	ReorderPoint      int       `gorm:"not null;default:10"          json:"reorder_point"`
	ReorderQuantity   int       `gorm:"not null;default:50"          json:"reorder_quantity"`
	LowStockAlert     bool      `gorm:"not null;default:false"       json:"low_stock_alert"`
	CreatedAt         time.Time `                                    json:"created_at"`
	UpdatedAt         time.Time `                                    json:"updated_at"`
}

func (Inventory) TableName() string { return "inventories" }

// InventoryLog records every stock movement for auditability.
type InventoryLog struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	InventoryID uint      `gorm:"not null;index"           json:"inventory_id"`
	ProductID   uint      `gorm:"not null;index"           json:"product_id"`
	Change      int       `gorm:"not null"                 json:"change"` // positive=add, negative=deduct
	Reason      string    `gorm:"not null"                 json:"reason"`
	Reference   string    `gorm:"default:''"               json:"reference"` // e.g. order ID
	CreatedAt   time.Time `                                json:"created_at"`
}

func (InventoryLog) TableName() string { return "inventory_logs" }

// DTOs

type SetStockRequest struct {
	ProductID       uint `json:"product_id"       binding:"required"`
	QuantityOnHand  int  `json:"quantity_on_hand" binding:"required,gte=0"`
	ReorderPoint    int  `json:"reorder_point"    binding:"omitempty,gte=0"`
	ReorderQuantity int  `json:"reorder_quantity" binding:"omitempty,gte=0"`
}

type AdjustStockRequest struct {
	Change    int    `json:"change"    binding:"required"`
	Reason    string `json:"reason"    binding:"required"`
	Reference string `json:"reference"`
}

type ReserveStockRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity"   binding:"required,gt=0"`
	Reference string `json:"reference"`
}

type InventoryResponse struct {
	ID                uint      `json:"id"`
	ProductID         uint      `json:"product_id"`
	QuantityOnHand    int       `json:"quantity_on_hand"`
	QuantityReserved  int       `json:"quantity_reserved"`
	QuantityAvailable int       `json:"quantity_available"`
	ReorderPoint      int       `json:"reorder_point"`
	ReorderQuantity   int       `json:"reorder_quantity"`
	LowStockAlert     bool      `json:"low_stock_alert"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ListInventoryQuery struct {
	PageToken     *string `form:"page_token"`
	PageSize      *int    `form:"page_size"`
	SortField     *string `form:"sort_field"`
	SortOrder     *string `form:"sort_order"`
	LowStockAlert *bool   `form:"low_stock_alert"`
	ProductID     *uint   `form:"product_id"`
}
