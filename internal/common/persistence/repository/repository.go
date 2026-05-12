package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/ecommerce/backend/internal/common/types"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Repository interface

// Repository is the generic CRUD + pagination contract every persistence
// implementation must satisfy.
type Repository[T any] interface {
	Create(ctx context.Context, entity *T) error
	Save(ctx context.Context, entity *T) error
	SaveAll(ctx context.Context, entities *[]T) error
	Update(ctx context.Context, id uint, entity *T) error
	Delete(ctx context.Context, entity *T) error
	SoftDelete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint, preloads ...string) (*T, error)
	GetByIDs(ctx context.Context, ids []uint) ([]T, error)
	GetAll(ctx context.Context, preloads ...string) ([]T, error)
	Exists(ctx context.Context, ids []uint) (bool, error)
	Find(ctx context.Context, conditions map[string]interface{}) ([]T, error)
	ListWithPagination(
		ctx context.Context,
		filter string,
		pageSize *int,
		cursorIDs []int64,
		sortBy types.SortBy,
		preloads ...string,
	) ([]T, types.PaginationInfo, error)
}

// RepositoryImpl — concrete implementation

// RepositoryImpl[T] satisfies Repository[T] for any GORM model T.
type RepositoryImpl[T any] struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewRepository constructs a new RepositoryImpl.
func NewRepository[T any](db *gorm.DB, logger *zap.Logger) *RepositoryImpl[T] {
	return &RepositoryImpl[T]{db: db, logger: logger}
}

// GetDB returns an in-flight transaction from ctx, or the base *gorm.DB.
func (r *RepositoryImpl[T]) GetDB(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey).(*gorm.DB); ok && tx != nil {
		return tx
	}
	return r.db
}

// CRUD

func (r *RepositoryImpl[T]) Create(ctx context.Context, entity *T) error {
	return r.GetDB(ctx).WithContext(ctx).Create(entity).Error
}

func (r *RepositoryImpl[T]) Save(ctx context.Context, entity *T) error {
	return r.GetDB(ctx).WithContext(ctx).Omit("CreatedAt").Save(entity).Error
}

func (r *RepositoryImpl[T]) SaveAll(ctx context.Context, entities *[]T) error {
	return r.GetDB(ctx).WithContext(ctx).Omit("CreatedAt").Save(entities).Error
}

func (r *RepositoryImpl[T]) Update(ctx context.Context, id uint, entity *T) error {
	return r.GetDB(ctx).WithContext(ctx).Where("id = ?", id).Updates(entity).Error
}

func (r *RepositoryImpl[T]) Delete(ctx context.Context, entity *T) error {
	return r.GetDB(ctx).WithContext(ctx).Delete(entity).Error
}

// SoftDelete sets the deleted_at timestamp (requires gorm.Model or DeletedAt field).
func (r *RepositoryImpl[T]) SoftDelete(ctx context.Context, id uint) error {
	var zero T
	return r.GetDB(ctx).WithContext(ctx).Delete(&zero, id).Error
}

func (r *RepositoryImpl[T]) GetByID(ctx context.Context, id uint, preloads ...string) (*T, error) {
	var entity T
	q := r.GetDB(ctx).WithContext(ctx).Where("id = ?", id)
	for _, p := range preloads {
		q = q.Preload(p)
	}
	if err := q.First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *RepositoryImpl[T]) GetByIDs(ctx context.Context, ids []uint) ([]T, error) {
	var entities []T
	err := r.GetDB(ctx).WithContext(ctx).Where("id IN ?", ids).Find(&entities).Error
	return entities, err
}

func (r *RepositoryImpl[T]) GetAll(ctx context.Context, preloads ...string) ([]T, error) {
	var entities []T
	q := r.GetDB(ctx).WithContext(ctx)
	for _, p := range preloads {
		q = q.Preload(p)
	}
	err := q.Find(&entities).Error
	return entities, err
}

func (r *RepositoryImpl[T]) Exists(ctx context.Context, ids []uint) (bool, error) {
	var count int64
	err := r.GetDB(ctx).WithContext(ctx).Model(new(T)).Where("id IN ?", ids).Count(&count).Error
	return count == int64(len(ids)), err
}

func (r *RepositoryImpl[T]) Find(ctx context.Context, conditions map[string]interface{}) ([]T, error) {
	var entities []T
	err := r.GetDB(ctx).WithContext(ctx).Where(conditions).Find(&entities).Error
	return entities, err
}

// Cursor-based pagination

func (r *RepositoryImpl[T]) ListWithPagination(
	ctx context.Context,
	filterClause string,
	pageSize *int,
	cursorIDs []int64,
	sortBy types.SortBy,
	preloads ...string,
) ([]T, types.PaginationInfo, error) {
	var entities []T
	var info types.PaginationInfo

	db := r.GetDB(ctx).WithContext(ctx).Model(new(T))

	// Apply raw filter clause if provided
	if filterClause != "" {
		db = db.Where(filterClause)
	}

	if len(cursorIDs) == 0 {
		// First request — compute pagination map
		var err error
		info, err = r.buildPaginationInfo(ctx, db, pageSize, sortBy)
		if err != nil {
			return nil, info, err
		}
		if len(info.Pages) > 0 {
			for _, id := range info.Pages[0] {
				cursorIDs = append(cursorIDs, id)
			}
		}
	}

	if len(cursorIDs) == 0 {
		return entities, info, nil
	}

	// Fetch the actual rows for this page
	q := r.GetDB(ctx).WithContext(ctx).Model(new(T)).Where("id IN ?", cursorIDs)
	for _, p := range preloads {
		q = q.Preload(p)
	}
	orderClause := buildOrderClause(sortBy)
	if orderClause != "" {
		q = q.Order(orderClause)
	}
	err := q.Find(&entities).Error
	return entities, info, err
}

// buildPaginationInfo runs the window-function query to partition all matching
// rows into pages and returns the page map and total count.
func (r *RepositoryImpl[T]) buildPaginationInfo(
	ctx context.Context,
	baseQuery *gorm.DB,
	pageSize *int,
	sortBy types.SortBy,
) (types.PaginationInfo, error) {
	var info types.PaginationInfo
	size := 10
	if pageSize != nil {
		size = *pageSize
	}

	orderClause := buildOrderClause(sortBy)
	if orderClause == "" {
		orderClause = "id ASC"
	}

	type pageRow struct {
		IDArray string
	}
	var rows []pageRow

	// Subquery: number each row; outer query: group into chunks of <size>
	// We clone baseQuery to keep the filters but override the Select.
	inner := baseQuery.Session(&gorm.Session{}).
		Select(fmt.Sprintf("id, ROW_NUMBER() OVER (ORDER BY %s) AS row_num", orderClause))

	err := r.GetDB(ctx).WithContext(ctx).
		Table("(?) AS numbered", inner).
		Select("array_to_string(array_agg(id), ',') AS id_array").
		Group(fmt.Sprintf("(row_num - 1) / %d", size)).
		Order(fmt.Sprintf("(row_num - 1) / %d", size)).
		Scan(&rows).Error
	if err != nil {
		return info, err
	}

	pages := make([][]int64, 0, len(rows))
	totalCount := 0
	for _, row := range rows {
		if row.IDArray == "" {
			continue
		}
		parts := strings.Split(row.IDArray, ",")
		page := make([]int64, 0, len(parts))
		for _, p := range parts {
			id, _ := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
			page = append(page, id)
		}
		totalCount += len(page)
		pages = append(pages, page)
	}

	info.Pages = pages
	info.TotalCountApprox = totalCount
	return info, nil
}

func buildOrderClause(s types.SortBy) string {
	if s.Field == "" {
		return ""
	}
	order := strings.ToUpper(s.Order)
	if order != "ASC" && order != "DESC" {
		order = "ASC"
	}
	return fmt.Sprintf("%s %s", s.Field, order)
}
