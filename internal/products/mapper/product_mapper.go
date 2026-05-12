package mapper

import "github.com/ecommerce/backend/internal/products/model"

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
