package mapper

import "github.com/ecommerce/backend/internal/categories/model"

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
