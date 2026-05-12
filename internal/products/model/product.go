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
	Name         string  `json:"name"          binding:"required,min=2,max=200"`
	Slug         string  `json:"slug"          binding:"required"`
	Description  string  `json:"description"`
	SKU          string  `json:"sku"           binding:"required"`
	Price        float64 `json:"price"         binding:"required,gt=0"`
	ComparePrice float64 `json:"compare_price" binding:"omitempty,gte=0"`
	CategoryID   uint    `json:"category_id"   binding:"required"`
	Brand        string  `json:"brand"`
	Tags         string  `json:"tags"`
	ImageURLs    string  `json:"image_urls"`
	Weight       float64 `json:"weight"`
	IsFeatured   bool    `json:"is_featured"`
}

type UpdateProductRequest struct {
	Name         string  `json:"name"          binding:"omitempty,min=2,max=200"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"         binding:"omitempty,gt=0"`
	ComparePrice float64 `json:"compare_price" binding:"omitempty,gte=0"`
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
	PageToken  *string  `form:"page_token"`
	PageSize   *int     `form:"page_size"`
	SortField  *string  `form:"sort_field"`
	SortOrder  *string  `form:"sort_order"`
	CategoryID *uint    `form:"category_id"`
	SellerID   *uint    `form:"seller_id"`
	IsActive   *bool    `form:"is_active"`
	IsFeatured *bool    `form:"is_featured"`
	MinPrice   *float64 `form:"min_price"`
	MaxPrice   *float64 `form:"max_price"`
	Search     *string  `form:"search"`
	Brand      *string  `form:"brand"`
}
