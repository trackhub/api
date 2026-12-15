package repository

import (
	"context"

	gormModel "github.com/trackhub/api/gorm/model"
	"gorm.io/gorm"
)

type PlaceImageRepository struct {
	db *gorm.DB
}

func NewPlaceImageRepository(db *gorm.DB) *PlaceImageRepository {
	return &PlaceImageRepository{db: db}
}

func (r *PlaceImageRepository) generateQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Model(&gormModel.PlaceImage{})
}

func (r *PlaceImageRepository) FindLatest(ctx context.Context, limit int, offset int) ([]gormModel.PlaceImage, error) {
	var places []gormModel.PlaceImage

	q := r.generateQuery(ctx).
		Preload("Place").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	tx := q.Find(&places)

	return places, tx.Error
}
