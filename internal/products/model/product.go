package model

import (
	"time"

	"gorm.io/gorm"
)

// Product is the core product entity.
type Product struct {
	ID           uint           `gorm:"primaryKey;autoIncrement"   json:"id"`
	Name         string         `gorm:"not null"                   json:"name"`
	Slug         string         `gorm:"uniqueIndex;not null"       json:"slug"`
	Description  string         `gorm:"type:text;default:''"       json:"description"`
	SKU          string         `gorm:"uniqueIndex;not null"       json:"sku"`
	Price        float64        `gorm:"not null;type:decimal(12,2)" json:"price"`
	ComparePrice float64        `gorm:"type:decimal(12,2);default:0" json:"compare_price"`
	CategoryID   uint           `gorm:"not null;index"             json:"category_id"`
	SellerID     uint           `gorm:"not null;index"             json:"seller_id"`
	Brand        string         `gorm:"default:''"                 json:"brand"`
	Tags         string         `gorm:"type:text;default:''"       json:"tags"`
	ImageURLs    string         `gorm:"type:text;default:''"       json:"image_urls"` // comma-separated
	IsActive     bool           `gorm:"not null;default:true"      json:"is_active"`
	IsFeatured   bool           `gorm:"not null;default:false"     json:"is_featured"`
	Weight       float64        `gorm:"type:decimal(8,3);default:0" json:"weight"`
	CreatedAt    time.Time      `                                  json:"created_at"`
	UpdatedAt    time.Time      `                                  json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index"                      json:"-"`
}

func (Product) TableName() string { return "products" }

// DTOs
type CreateProductRequest struct {
	Name         string  `json:"name"`
	Slug         string  `json:"slug"`
	Description  string  `json:"description"`
	SKU          string  `json:"sku"`
	Price        float64 `json:"price"`
	ComparePrice float64 `json:"compare_price"`
	CategoryID   uint    `json:"category_id"`
	Brand        string  `json:"brand"`
	Tags         string  `json:"tags"`
	ImageURLs    string  `json:"image_urls"`
	Weight       float64 `json:"weight"`
	IsFeatured   bool    `json:"is_featured"`
}

type UpdateProductRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	ComparePrice float64 `json:"compare_price"`
	CategoryID   uint    `json:"category_id"`
	Brand        string  `json:"brand"`
	Tags         string  `json:"tags"`
	ImageURLs    string  `json:"image_urls"`
	Weight       float64 `json:"weight"`
	IsActive     *bool   `json:"is_active"`
	IsFeatured   *bool   `json:"is_featured"`
}

type ProductResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Description  string    `json:"description"`
	SKU          string    `json:"sku"`
	Price        float64   `json:"price"`
	ComparePrice float64   `json:"compare_price"`
	CategoryID   uint      `json:"category_id"`
	SellerID     uint      `json:"seller_id"`
	Brand        string    `json:"brand"`
	Tags         string    `json:"tags"`
	ImageURLs    string    `json:"image_urls"`
	IsActive     bool      `json:"is_active"`
	IsFeatured   bool      `json:"is_featured"`
	Weight       float64   `json:"weight"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ListProductsQuery struct {
	PageToken  *string  `json:"page_token"`
	PageSize   *int     `json:"page_size"`
	SortField  *string  `json:"sort_field"`
	SortOrder  *string  `json:"sort_order"`
	CategoryID *uint    `json:"category_id"`
	SellerID   *uint    `json:"seller_id"`
	IsActive   *bool    `json:"is_active"`
	IsFeatured *bool    `json:"is_featured"`
	MinPrice   *float64 `json:"min_price"`
	MaxPrice   *float64 `json:"max_price"`
	Search     *string  `json:"search"`
	Brand      *string  `json:"brand"`
}
