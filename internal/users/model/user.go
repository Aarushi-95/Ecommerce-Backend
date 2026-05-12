// Package model defines the User domain entity and its database representation.
package model

import (
	"time"

	"gorm.io/gorm"
)

// User is the core user entity persisted in the `users` table.
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"   json:"id"`
	FirstName string         `gorm:"not null"                    json:"first_name"`
	LastName  string         `gorm:"not null"                    json:"last_name"`
	Email     string         `gorm:"uniqueIndex;not null"        json:"email"`
	Password  string         `gorm:"not null"                    json:"-"`
	Phone     string         `gorm:"default:''"                  json:"phone"`
	Role      string         `gorm:"not null;default:'CUSTOMER'" json:"role"`
	IsActive  bool           `gorm:"not null;default:true"       json:"is_active"`
	Avatar    string         `gorm:"default:''"                  json:"avatar"`
	CreatedAt time.Time      `                                   json:"created_at"`
	UpdatedAt time.Time      `                                   json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                       json:"-"`

	// Associations
	Addresses []Address `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
}

func (User) TableName() string { return "users" }

// Address stores a user's delivery/billing address.
type Address struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint      `gorm:"not null;index"           json:"user_id"`
	Line1      string    `gorm:"not null"                 json:"line1"`
	Line2      string    `gorm:"default:''"               json:"line2"`
	City       string    `gorm:"not null"                 json:"city"`
	State      string    `gorm:"not null"                 json:"state"`
	Country    string    `gorm:"not null"                 json:"country"`
	PostalCode string    `gorm:"not null"                 json:"postal_code"`
	IsDefault  bool      `gorm:"not null;default:false"   json:"is_default"`
	CreatedAt  time.Time `                                json:"created_at"`
	UpdatedAt  time.Time `                                json:"updated_at"`
}

func (Address) TableName() string { return "addresses" }

// DTO types used between handler ↔ service ↔ repository

// CreateUserRequest is the input DTO for user registration.
type CreateUserRequest struct {
	FirstName string `json:"first_name" binding:"required,min=1,max=100"`
	LastName  string `json:"last_name"  binding:"required,min=1,max=100"`
	Email     string `json:"email"      binding:"required,email"`
	Password  string `json:"password"   binding:"required,min=8"`
	Phone     string `json:"phone"`
	Role      string `json:"role"       binding:"omitempty,oneof=ADMIN CUSTOMER SELLER"`
}

// UpdateUserRequest is the input DTO for profile updates.
type UpdateUserRequest struct {
	FirstName string `json:"first_name" binding:"omitempty,min=1,max=100"`
	LastName  string `json:"last_name"  binding:"omitempty,min=1,max=100"`
	Phone     string `json:"phone"`
	Avatar    string `json:"avatar"`
}

// UpdateUserRoleRequest is used by ADMINs to change user privileges.
type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=ADMIN CUSTOMER SELLER"`
}

// UserResponse is the output DTO for user data (password excluded).
type UserResponse struct {
	ID        uint      `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	Avatar    string    `json:"avatar"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListUsersQuery holds list/filter/sort/pagination params.
type ListUsersQuery struct {
	PageToken *string `form:"page_token"`
	PageSize  *int    `form:"page_size"`
	SortField *string `form:"sort_field"`
	SortOrder *string `form:"sort_order"`
	Role      *string `form:"role"`
	IsActive  *bool   `form:"is_active"`
	Search    *string `form:"search"`
}
