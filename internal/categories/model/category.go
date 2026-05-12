// Package model defines the Category domain entity and DTOs.
package model

import "time"

// Category represents a product category (supports nested/hierarchical categories).
type Category struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string     `gorm:"not null;uniqueIndex"     json:"name"`
	Slug        string     `gorm:"not null;uniqueIndex"     json:"slug"`
	Description string     `gorm:"default:''"               json:"description"`
	ImageURL    string     `gorm:"default:''"               json:"image_url"`
	ParentID    *uint      `gorm:"index"                    json:"parent_id,omitempty"`
	IsActive    bool       `gorm:"not null;default:true"    json:"is_active"`
	SortOrder   int        `gorm:"default:0"                json:"sort_order"`
	CreatedAt   time.Time  `                                json:"created_at"`
	UpdatedAt   time.Time  `                                json:"updated_at"`

	Parent   *Category  `gorm:"foreignKey:ParentID"   json:"parent,omitempty"`
	Children []Category `gorm:"foreignKey:ParentID"   json:"children,omitempty"`
}

func (Category) TableName() string { return "categories" }

// DTOs

type CreateCategoryRequest struct {
	Name        string `json:"name"        binding:"required,min=2,max=100"`
	Slug        string `json:"slug"        binding:"required"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	ParentID    *uint  `json:"parent_id"`
	SortOrder   int    `json:"sort_order"`
}

type UpdateCategoryRequest struct {
	Name        string `json:"name"        binding:"omitempty,min=2,max=100"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	IsActive    *bool  `json:"is_active"`
	SortOrder   int    `json:"sort_order"`
}

type CategoryResponse struct {
	ID          uint               `json:"id"`
	Name        string             `json:"name"`
	Slug        string             `json:"slug"`
	Description string             `json:"description"`
	ImageURL    string             `json:"image_url"`
	ParentID    *uint              `json:"parent_id,omitempty"`
	IsActive    bool               `json:"is_active"`
	SortOrder   int                `json:"sort_order"`
	Children    []CategoryResponse `json:"children,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type ListCategoriesQuery struct {
	PageToken *string `form:"page_token"`
	PageSize  *int    `form:"page_size"`
	SortField *string `form:"sort_field"`
	SortOrder *string `form:"sort_order"`
	IsActive  *bool   `form:"is_active"`
	ParentID  *uint   `form:"parent_id"`
	Search    *string `form:"search"`
}
