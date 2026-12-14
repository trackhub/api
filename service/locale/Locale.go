package locale

import (
	gormModel "github.com/trackhub/api/gorm/model"
	graphModel "github.com/trackhub/api/graph/model"
)

func TrackName(t gormModel.Track, locale *graphModel.Locale) *string {
	if locale == nil {
		return t.NameEn
	}

	if locale.String() == graphModel.LocaleBg.String() {
		return t.NameBg
	}

	return t.NameEn
}

func PlaceName(p *gormModel.Place, locale *graphModel.Locale) *string {
	if locale == nil || locale.String() == graphModel.LocaleEn.String() {
		return &p.NameEn
	}

	var localized string
	switch locale.String() {
	case graphModel.LocaleBg.String():
		localized = p.NameBg
	}

	if localized != "" {
		return &localized
	}

	return &p.NameEn
}
