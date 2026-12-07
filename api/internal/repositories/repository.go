package repositories

import (
	"context"
	"errors"
	"online-store-api/internal"
	"online-store-api/internal/models"
	"uuid"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

func translate(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

type Repository[T any] struct {
	db *gorm.DB
}

func (r Repository[T]) ListAll(ctx context.Context) ([]T, error) {
	return gorm.G[T](r.db).Find(ctx)
}

func (r Repository[T]) List(ctx context.Context, base gorm.Interface[T], params models.PaginatedParams) (*models.PaginatedResponse[T], error) {
	/* Validate params */
	err := internal.Validate(params)
	if err != nil {
		return nil, err
	}

	/* + 1 to check for next page availability */
	limit := params.PageSize + 1
	offset := (params.Page - 1) * params.PageSize

	data, err := base.
		Order("id").
		Limit(limit).
		Offset(offset).
		Find(ctx)
	if err != nil {
		return nil, err
	}

	/* Check what would be the first result of the previous page to see if it exists */
	var prev bool = false
	if offset >= params.PageSize {
		p, err := base.
			Order("id").
			Limit(1).
			Offset(offset - params.PageSize).
			Find(ctx)

		if err != nil {
			return nil, err
		}

		prev = len(p) > 0
	}

	var next bool = false
	/* Check for next */
	if len(data) > params.PageSize {
		next = true
		/* Cutoff the last */
		data = data[:params.PageSize]
	}

	return &models.PaginatedResponse[T]{
		Current:  uint(params.Page),
		Next:     next,
		Previous: prev,
		Data:     data,
	}, nil
}

func (r Repository[T]) FindByID(ctx context.Context, id uuid.UUID) (*T, error) {
	v, err := gorm.G[T](r.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return &v, nil
}

func (r Repository[T]) Create(ctx context.Context, v *T) error {
	return gorm.G[T](r.db).Create(ctx, v)
}

func (r Repository[T]) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := gorm.G[T](r.db).Where("id = ?", id).Delete(ctx)
	return err
}
