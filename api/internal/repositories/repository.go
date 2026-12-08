package repositories

import (
	"context"
	"errors"
	"online-store-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

func TranslateError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

type Repository[T any] struct {
	DB *gorm.DB
}

func (r Repository[T]) ListAll(ctx context.Context) ([]T, error) {
	return gorm.G[T](r.DB).Find(ctx)
}

func (r Repository[T]) List(ctx context.Context, base gorm.Interface[T], params models.PaginatedParams) (*models.PaginatedResponse[T], error) {
	limit := params.PageSize
	offset := (params.Page - 1) * params.PageSize

	total, err := base.Count(ctx, "*")
	if err != nil {
		return nil, TranslateError(err)
	}

	data, err := base.
		Order("id").
		Limit(limit).
		Offset(offset).
		Find(ctx)
	if err != nil {
		return nil, TranslateError(err)
	}

	/* if current offset - params.pageSize would give a result, there could be a previous page */
	next := (offset+params.PageSize >= int(total))
	prev := (offset-params.PageSize <= int(total)) && (offset-params.PageSize > 0)

	return &models.PaginatedResponse[T]{
		Total:    uint(total),
		Current:  uint(params.Page),
		Next:     next,
		Previous: prev,
		Data:     data,
	}, nil
}

func (r Repository[T]) FindByID(ctx context.Context, id uuid.UUID) (*T, error) {
	v, err := gorm.G[T](r.DB).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, TranslateError(err)
	}
	return &v, nil
}

func (r Repository[T]) Create(ctx context.Context, v *T) error {
	return gorm.G[T](r.DB).Create(ctx, v)
}

func (r Repository[T]) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := gorm.G[T](r.DB).Where("id = ?", id).Delete(ctx)
	return err
}
