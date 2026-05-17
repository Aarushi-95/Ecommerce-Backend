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
	ProductID       uint `json:"product_id"`
	QuantityOnHand  int  `json:"quantity_on_hand"`
	ReorderPoint    int  `json:"reorder_point"`
	ReorderQuantity int  `json:"reorder_quantity"`
}

type AdjustStockRequest struct {
	Change    int    `json:"change"`
	Reason    string `json:"reason"`
	Reference string `json:"reference"`
}

type ReserveStockRequest struct {
	ProductID uint   `json:"product_id"`
	Quantity  int    `json:"quantity"`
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
	PageToken     *string `json:"page_token"`
	PageSize      *int    `json:"page_size"`
	SortField     *string `json:"sort_field"`
	SortOrder     *string `json:"sort_order"`
	LowStockAlert *bool   `json:"low_stock_alert"`
	ProductID     *uint   `json:"product_id"`
}
