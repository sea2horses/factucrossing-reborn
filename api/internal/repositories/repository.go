package repositories

import (
	"context"
	"errors"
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
