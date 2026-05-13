package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/sorting"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/products/mapper"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/persistence"
	categoryPersistence "github.com/ecommerce/backend/internal/categories/persistence"
	inventoryService "github.com/ecommerce/backend/internal/inventory/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=product_service.go -destination=product_service_mock.go -package=service

type ProductService interface {
	CreateProduct(ctx context.Context, sellerID uint, req model.CreateProductRequest) (*model.ProductResponse, error)
	GetProductByID(ctx context.Context, id uint) (*model.ProductResponse, error)
	GetProductBySlug(ctx context.Context, slug string) (*model.ProductResponse, error)
	UpdateProduct(ctx context.Context, id uint, sellerID uint, req model.UpdateProductRequest) (*model.ProductResponse, error)
	DeleteProduct(ctx context.Context, id uint, sellerID uint) error
	ListProducts(ctx context.Context, query model.ListProductsQuery) ([]model.ProductResponse, types.PaginationInfo, error)
}

type productServiceImpl struct {
	repo         persistence.ProductRepository
	categoryRepo categoryPersistence.CategoryRepository
	inventorySvc inventoryService.InventoryService
	logger       *zap.Logger
}

func NewProductService(repo persistence.ProductRepository, categoryRepo categoryPersistence.CategoryRepository, inventorySvc inventoryService.InventoryService, logger *zap.Logger) ProductService {
	return &productServiceImpl{repo: repo, categoryRepo: categoryRepo, inventorySvc: inventorySvc, logger: logger}
}

func (s *productServiceImpl) CreateProduct(ctx context.Context, sellerID uint, req model.CreateProductRequest) (*model.ProductResponse, error) {
	// Unique SKU check
	existing, err := s.repo.FindBySKU(ctx, req.SKU)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if existing != nil && existing.ID != 0 {
		return nil, apperror.NewConflictError(fmt.Sprintf("SKU '%s' already exists", req.SKU))
	}

	// Unique slug check
	existingSlug, err := s.repo.FindBySlug(ctx, strings.ToLower(req.Slug))
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if existingSlug != nil && existingSlug.ID != 0 {
		return nil, apperror.NewConflictError(fmt.Sprintf("slug '%s' already exists", req.Slug))
	}

	// Category existence check
	if _, err := s.categoryRepo.GetByID(ctx, req.CategoryID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperror.NewBadRequestError(fmt.Sprintf("category %d does not exist", req.CategoryID))
		}
		return nil, err
	}

	p := &model.Product{
		Name:         req.Name,
		Slug:         strings.ToLower(req.Slug),
		Description:  req.Description,
		SKU:          req.SKU,
		Price:        req.Price,
		ComparePrice: req.ComparePrice,
		CategoryID:   req.CategoryID,
		SellerID:     sellerID,
		Brand:        req.Brand,
		Tags:         req.Tags,
		ImageURLs:    req.ImageURLs,
		Weight:       req.Weight,
		IsFeatured:   req.IsFeatured,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	resp := mapper.ToProductResponse(*p)
	return &resp, nil
}

func (s *productServiceImpl) GetProductByID(ctx context.Context, id uint) (*model.ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("product %d not found", id))
	}
	resp := mapper.ToProductResponse(*p)
	return &resp, nil
}

func (s *productServiceImpl) GetProductBySlug(ctx context.Context, slug string) (*model.ProductResponse, error) {
	p, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("product '%s' not found", slug))
	}
	resp := mapper.ToProductResponse(*p)
	return &resp, nil
}

func (s *productServiceImpl) UpdateProduct(ctx context.Context, id uint, sellerID uint, req model.UpdateProductRequest) (*model.ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("product %d not found", id))
	}
	// Ownership check (non-admin sellers may only edit own products)
	if sellerID != 0 && p.SellerID != sellerID {
		return nil, apperror.NewForbiddenError("you do not own this product")
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.Price > 0 {
		p.Price = req.Price
	}
	if req.ComparePrice >= 0 {
		p.ComparePrice = req.ComparePrice
	}
	if req.CategoryID != 0 {
		if _, err := s.categoryRepo.GetByID(ctx, req.CategoryID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, apperror.NewBadRequestError(fmt.Sprintf("category %d does not exist", req.CategoryID))
			}
			return nil, err
		}
		p.CategoryID = req.CategoryID
	}
	if req.Brand != "" {
		p.Brand = req.Brand
	}
	if req.Tags != "" {
		p.Tags = req.Tags
	}
	if req.ImageURLs != "" {
		p.ImageURLs = req.ImageURLs
	}
	if req.Weight > 0 {
		p.Weight = req.Weight
	}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}
	if req.IsFeatured != nil {
		p.IsFeatured = *req.IsFeatured
	}
	if err := s.repo.Save(ctx, p); err != nil {
		return nil, err
	}
	resp := mapper.ToProductResponse(*p)
	return &resp, nil
}

func (s *productServiceImpl) DeleteProduct(ctx context.Context, id uint, sellerID uint) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("product %d not found", id))
	}
	if sellerID != 0 && p.SellerID != sellerID {
		return apperror.NewForbiddenError("you do not own this product")
	}
	if err := s.inventorySvc.DeleteInventoryByProductID(ctx, id); err != nil {
		s.logger.Warn("failed to delete inventory for product", zap.Uint("product_id", id), zap.Error(err))
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *productServiceImpl) ListProducts(ctx context.Context, query model.ListProductsQuery) ([]model.ProductResponse, types.PaginationInfo, error) {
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
	products, pageInfo, err := s.repo.ListProducts(ctx, filterClause, pageSize, *cursorIDs, sortBy)
	if err != nil {
		return nil, pageInfo, err
	}
	return mapper.ToProductResponses(products), pageInfo, nil
}

func (s *productServiceImpl) buildFilters(q model.ListProductsQuery) []types.FilterType {
	var fts []types.FilterType
	if q.CategoryID != nil {
		fts = append(fts, types.FilterType{Field: "category_id", Type: "is", Value: []interface{}{*q.CategoryID}})
	}
	if q.SellerID != nil {
		fts = append(fts, types.FilterType{Field: "seller_id", Type: "is", Value: []interface{}{*q.SellerID}})
	}
	if q.IsActive != nil {
		fts = append(fts, types.FilterType{Field: "is_active", Type: "is", Value: []interface{}{*q.IsActive}})
	}
	if q.IsFeatured != nil {
		fts = append(fts, types.FilterType{Field: "is_featured", Type: "is", Value: []interface{}{*q.IsFeatured}})
	}
	if q.Brand != nil {
		fts = append(fts, types.FilterType{Field: "brand", Type: "is", Value: []interface{}{*q.Brand}})
	}
	if q.MinPrice != nil {
		fts = append(fts, types.FilterType{Field: "price", Type: "greaterThan", Value: *q.MinPrice})
	}
	if q.MaxPrice != nil {
		fts = append(fts, types.FilterType{Field: "price", Type: "lessThan", Value: *q.MaxPrice})
	}
	if q.Search != nil && *q.Search != "" {
		fts = append(fts, types.FilterType{Field: "name", Type: "contains", Value: *q.Search})
	}
	return fts
}
