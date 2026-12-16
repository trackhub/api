package repository

import (
	"context"
	"errors"

	gormModel "github.com/trackhub/api/gorm/model"
	"gorm.io/gorm"
)

type PlaceRepository struct {
	db *gorm.DB
}

func NewPlaceRepository(db *gorm.DB) *PlaceRepository {
	return &PlaceRepository{db: db}
}

func (r *PlaceRepository) GetBySlugOrId(ctx context.Context, id string) (*gormModel.Place, error) {
	// @TODO search slug table for "old" slug, e.g. edited

	var place gormModel.Place
	if err := r.db.WithContext(ctx).Preload("Images").Where("id = ?", id).First(&place).Error; err == nil {
		return &place, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Preload("Images").Where("slug = ?", id).First(&place).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("place " + id + " not found")
		}
		return nil, err
	}

	return &place, nil
}

func (r *PlaceRepository) FindAllNearTrack(ctx context.Context, track *gormModel.Track, allowedTolerance float64) ([]gormModel.Place, error) {
	var places []gormModel.Place

	q := r.db.WithContext(ctx).
		Model(&gormModel.Place{}).
		Preload("Images").
		Where("lat <= ?", track.PointNorthEastLat+allowedTolerance).
		Where("lat >= ?", track.PointSouthWestLat-allowedTolerance).
		Where("lng <= ?", track.PointNorthEastLng+allowedTolerance).
		Where("lng >= ?", track.PointSouthWestLng-allowedTolerance)

	tx := q.Find(&places)

	return places, tx.Error
}

func (r *PlaceRepository) FindAllPublicNotInId(ctx context.Context, ids []string, limit int, neLat, swLat, neLon, swLon float64) ([]gormModel.Place, error) {
	var places []gormModel.Place

	q := r.db.WithContext(ctx).
		Model(&gormModel.Place{}).
		Preload("Images").
		Where("lat <= ?", neLat).
		Where("lat >= ?", swLat).
		Where("lng <= ?", neLon).
		Where("lng >= ?", swLon)

	if len(ids) > 0 {
		q = q.Where("id NOT IN ?", ids)
	}

	tx := q.Limit(limit).Find(&places)

	return places, tx.Error
}

func (r *PlaceRepository) FindAll(ctx context.Context, limit int, offset *int, orderBy string) ([]gormModel.Place, int64, error) {
	var places []gormModel.Place
	var totalItems int64

	q := r.db.WithContext(ctx).Model(&gormModel.Place{})

	if err := q.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	if orderBy == "" {
		orderBy = "id DESC"
	}
	q = q.Preload("Images").Order(orderBy)

	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset != nil && *offset >= 0 {
		q = q.Offset(*offset)
	}

	if err := q.Find(&places).Error; err != nil {
		return nil, 0, err
	}

	return places, totalItems, nil
}
