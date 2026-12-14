package repository

import (
	"context"

	gormModel "github.com/trackhub/api/gorm/model"
	"gorm.io/gorm"
)

type TrackImageRepository struct {
	db *gorm.DB
}

func NewTrackImageRepository(db *gorm.DB) *TrackImageRepository {
	return &TrackImageRepository{db: db}
}

func (r *TrackImageRepository) generateQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Model(&gormModel.TrackImage{})
}

func (r *TrackImageRepository) FindLatest(ctx context.Context, limit int, offset int) ([]gormModel.TrackImage, error) {
	var tracks []gormModel.TrackImage

	q := r.generateQuery(ctx).
		Preload("Track").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	tx := q.Find(&tracks)

	return tracks, tx.Error
}
