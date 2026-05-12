package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ecommerce/backend/internal/categories/mapper"
	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/persistence"
	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/sorting"
	"github.com/ecommerce/backend/internal/common/types"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=category_service.go -destination=category_service_mock.go -package=service

type CategoryService interface {
	CreateCategory(ctx context.Context, req model.CreateCategoryRequest) (*model.CategoryResponse, error)
	GetCategoryByID(ctx context.Context, id uint) (*model.CategoryResponse, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*model.CategoryResponse, error)
	UpdateCategory(ctx context.Context, id uint, req model.UpdateCategoryRequest) (*model.CategoryResponse, error)
	DeleteCategory(ctx context.Context, id uint) error
	ListCategories(ctx context.Context, query model.ListCategoriesQuery) ([]model.CategoryResponse, types.PaginationInfo, error)
	GetTree(ctx context.Context) ([]model.CategoryResponse, error)
}

type categoryServiceImpl struct {
	repo   persistence.CategoryRepository
	logger *zap.Logger
}

func NewCategoryService(repo persistence.CategoryRepository, logger *zap.Logger) CategoryService {
	return &categoryServiceImpl{repo: repo, logger: logger}
}

func (s *categoryServiceImpl) CreateCategory(ctx context.Context, req model.CreateCategoryRequest) (*model.CategoryResponse, error) {
	// Unique slug check
	existing, err := s.repo.FindBySlug(ctx, req.Slug)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if existing != nil {
		return nil, apperror.NewConflictError(fmt.Sprintf("slug '%s' already exists", req.Slug))
	}

	// Validate parent exists
	if req.ParentID != nil {
		if _, err := s.repo.GetByID(ctx, *req.ParentID); err != nil {
			return nil, apperror.NewNotFoundError(fmt.Sprintf("parent category %d not found", *req.ParentID))
		}
	}

	cat := &model.Category{
		Name:        req.Name,
		Slug:        strings.ToLower(req.Slug),
		Description: req.Description,
		ImageURL:    req.ImageURL,
		ParentID:    req.ParentID,
		SortOrder:   req.SortOrder,
		IsActive:    true,
	}

	if err := s.repo.Create(ctx, cat); err != nil {
		return nil, err
	}

	resp := mapper.ToCategoryResponse(*cat)
	return &resp, nil
}

func (s *categoryServiceImpl) GetCategoryByID(ctx context.Context, id uint) (*model.CategoryResponse, error) {
	cat, err := s.repo.GetByID(ctx, id, "Children", "Parent")
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("category %d not found", id))
	}
	resp := mapper.ToCategoryResponse(*cat)
	return &resp, nil
}

func (s *categoryServiceImpl) GetCategoryBySlug(ctx context.Context, slug string) (*model.CategoryResponse, error) {
	cat, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("category '%s' not found", slug))
	}
	resp := mapper.ToCategoryResponse(*cat)
	return &resp, nil
}

func (s *categoryServiceImpl) UpdateCategory(ctx context.Context, id uint, req model.UpdateCategoryRequest) (*model.CategoryResponse, error) {
	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("category %d not found", id))
	}
	if req.Name != "" {
		cat.Name = req.Name
	}
	if req.Description != "" {
		cat.Description = req.Description
	}
	if req.ImageURL != "" {
		cat.ImageURL = req.ImageURL
	}
	if req.IsActive != nil {
		cat.IsActive = *req.IsActive
	}
	if req.SortOrder != 0 {
		cat.SortOrder = req.SortOrder
	}
	if err := s.repo.Save(ctx, cat); err != nil {
		return nil, err
	}
	resp := mapper.ToCategoryResponse(*cat)
	return &resp, nil
}

func (s *categoryServiceImpl) DeleteCategory(ctx context.Context, id uint) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("category %d not found", id))
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *categoryServiceImpl) ListCategories(ctx context.Context, query model.ListCategoriesQuery) ([]model.CategoryResponse, types.PaginationInfo, error) {
	filterTypes := s.buildFilters(query)
	fc := &filters.FilterContext{}
	filterClause := ""
	if len(filterTypes) > 0 {
		clause, err := fc.ApplyFilters(filterTypes)
		if err != nil {
			return nil, types.PaginationInfo{}, apperror.NewBadRequestError(err.Error())
		}
		filterClause = *clause
	}
	cursorIDs, pageSize, err := pagination.ParsePagination(query.PageToken, query.PageSize)
	if err != nil {
		return nil, types.PaginationInfo{}, apperror.NewBadRequestError(err.Error())
	}
	sortBy := sorting.ParseSortBy(query.SortField, query.SortOrder)
	cats, pageInfo, err := s.repo.ListCategories(ctx, filterClause, pageSize, *cursorIDs, sortBy)
	if err != nil {
		return nil, pageInfo, err
	}
	return mapper.ToCategoryResponses(cats), pageInfo, nil
}

func (s *categoryServiceImpl) GetTree(ctx context.Context) ([]model.CategoryResponse, error) {
	roots, err := s.repo.FindByParentID(ctx, nil)
	if err != nil {
		return nil, err
	}
	return mapper.ToCategoryResponses(roots), nil
}

func (s *categoryServiceImpl) buildFilters(q model.ListCategoriesQuery) []types.FilterType {
	var fts []types.FilterType
	if q.IsActive != nil {
		fts = append(fts, types.FilterType{Field: "is_active", Type: "is", Value: []interface{}{*q.IsActive}})
	}
	if q.ParentID != nil {
		fts = append(fts, types.FilterType{Field: "parent_id", Type: "is", Value: []interface{}{*q.ParentID}})
	}
	if q.Search != nil && *q.Search != "" {
		fts = append(fts, types.FilterType{Field: "name", Type: "contains", Value: *q.Search})
	}
	return fts
}
