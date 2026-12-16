package model

import "time"

const PLACE_TYPE_GENERIC = 0
const PLACE_TYPE_DRINKING_FOUNTAIN = 1
const PLACE_TYPE_RESTAURANT = 2

type Place struct {
	ID            string `gorm:"type:uuid;primaryKey"`
	NameEn        string
	NameBg        string
	DescriptionEn string
	Slug          *string
	Lat           float64
	Lng           float64
	Type          int16
	IsAttraction  bool
	CreatedAt     time.Time
	Images        []PlaceImage `gorm:"foreignKey:PlaceId"`
}

func (Place) TableName() string {
	return "place"
}

func (t Place) SlugOrId() string {
	if t.Slug != nil {
		return *t.Slug
	}

	return t.ID
}
