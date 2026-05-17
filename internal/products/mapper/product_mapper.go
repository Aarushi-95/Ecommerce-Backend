package mapper

import (
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/server"
)

func ToProductResponse(p model.Product) model.ProductResponse {
	return model.ProductResponse{
		ID: p.ID, Name: p.Name, Slug: p.Slug, Description: p.Description,
		SKU: p.SKU, Price: p.Price, ComparePrice: p.ComparePrice,
		CategoryID: p.CategoryID, SellerID: p.SellerID, Brand: p.Brand,
		Tags: p.Tags, ImageURLs: p.ImageURLs, IsActive: p.IsActive,
		IsFeatured: p.IsFeatured, Weight: p.Weight,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func ToProductResponses(products []model.Product) []model.ProductResponse {
	out := make([]model.ProductResponse, 0, len(products))
	for _, p := range products {
		out = append(out, ToProductResponse(p))
	}
	return out
}

func ToServerProductResponse(p model.ProductResponse) server.ProductResponse {
	var brand *string
	if p.Brand != "" {
		brand = &p.Brand
	}
	var catID *int64
	if p.CategoryID != 0 {
		cid := int64(p.CategoryID)
		catID = &cid
	}
	var comparePrice *float64
	if p.ComparePrice != 0 {
		comparePrice = &p.ComparePrice
	}
	var description *string
	if p.Description != "" {
		description = &p.Description
	}
	var imageUrls *string
	if p.ImageURLs != "" {
		imageUrls = &p.ImageURLs
	}
	var tags *string
	if p.Tags != "" {
		tags = &p.Tags
	}
	var weight *float64
	if p.Weight != 0 {
		weight = &p.Weight
	}

	return server.ProductResponse{
		Id:           int64(p.ID),
		Name:         p.Name,
		Slug:         p.Slug,
		Description:  description,
		Sku:          p.SKU,
		Price:        p.Price,
		ComparePrice: comparePrice,
		CategoryId:   catID,
		Brand:        brand,
		Tags:         tags,
		ImageUrls:    imageUrls,
		IsActive:     p.IsActive,
		IsFeatured:   p.IsFeatured,
		Weight:       weight,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func ToServerProductResponses(products []model.ProductResponse) *[]server.ProductResponse {
	out := make([]server.ProductResponse, len(products))
	for i, p := range products {
		out[i] = ToServerProductResponse(p)
	}
	return &out
}
