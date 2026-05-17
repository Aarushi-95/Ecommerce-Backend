package mapper

import (
	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/server"
)

func ToCategoryResponse(c model.Category) model.CategoryResponse {
	resp := model.CategoryResponse{
		ID:          c.ID,
		Name:        c.Name,
		Slug:        c.Slug,
		Description: c.Description,
		ImageURL:    c.ImageURL,
		ParentID:    c.ParentID,
		IsActive:    c.IsActive,
		SortOrder:   c.SortOrder,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
	if len(c.Children) > 0 {
		resp.Children = ToCategoryResponses(c.Children)
	}
	return resp
}

func ToCategoryResponses(cats []model.Category) []model.CategoryResponse {
	out := make([]model.CategoryResponse, 0, len(cats))
	for _, c := range cats {
		out = append(out, ToCategoryResponse(c))
	}
	return out
}

func ToServerCategoryResponse(c *model.CategoryResponse) server.CategoryResponse {
	var description *string
	if c.Description != "" {
		description = &c.Description
	}

	var imageUrl *string
	if c.ImageURL != "" {
		imageUrl = &c.ImageURL
	}

	var parentId *int64
	if c.ParentID != nil {
		val := int64(*c.ParentID)
		parentId = &val
	}

	var sortOrder *int
	if c.SortOrder != 0 {
		sortOrder = &c.SortOrder
	}

	return server.CategoryResponse{
		Id:          int64(c.ID),
		Name:        c.Name,
		Slug:        c.Slug,
		Description: description,
		ImageUrl:    imageUrl,
		ParentId:    parentId,
		IsActive:    c.IsActive,
		SortOrder:   sortOrder,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func ToServerCategoryResponses(cats []model.CategoryResponse) *[]server.CategoryResponse {
	out := make([]server.CategoryResponse, len(cats))
	for i, c := range cats {
		out[i] = ToServerCategoryResponse(&c)
	}
	return &out
}
