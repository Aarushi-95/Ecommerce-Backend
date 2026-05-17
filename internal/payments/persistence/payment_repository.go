package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/payments/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=payment_repository.go -destination=payment_repository_mock.go -package=persistence

type PaymentRepository interface {
	repository.Repository[model.Payment]
	FindByProviderRef(ctx context.Context, providerRef string) (*model.Payment, error)
	ListPayments(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Payment, types.PaginationInfo, error)
}

type paymentRepositoryImpl struct {
	*repository.RepositoryImpl[model.Payment]
	db     *gorm.DB
	logger *zap.Logger
}

func NewPaymentRepository(db *gorm.DB, logger *zap.Logger) PaymentRepository {
	return &paymentRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Payment](db, logger),
		db:             db,
		logger:         logger,
	}
}

func (r *paymentRepositoryImpl) FindByProviderRef(ctx context.Context, providerRef string) (*model.Payment, error) {
	var p model.Payment
	err := r.GetDB(ctx).WithContext(ctx).Where("provider_ref = ?", providerRef).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepositoryImpl) ListPayments(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Payment, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy)
}
