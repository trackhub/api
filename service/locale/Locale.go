package locale

import (
	gormModel "github.com/trackhub/api/gorm/model"
	graphModel "github.com/trackhub/api/graph/model"
)

func localizedOptionalString(en, bg *string, locale *graphModel.Locale) *string {
	if locale == nil || locale.String() == graphModel.LocaleEn.String() {
		return en
	}

	var localized *string
	switch locale.String() {
	case graphModel.LocaleBg.String():
		localized = bg
	}

	if localized != nil && *localized != "" {
		return localized
	}

	return en
}

func TrackName(t gormModel.Track, locale *graphModel.Locale) *string {
	return localizedOptionalString(t.NameEn, t.NameBg, locale)
}

func TrackDescription(t gormModel.Track, locale *graphModel.Locale) *string {
	return localizedOptionalString(t.DescriptionEn, t.DescriptionBg, locale)
}

func PlaceName(p *gormModel.Place, locale *graphModel.Locale) *string {
	return localizedOptionalString(&p.NameEn, &p.NameBg, locale)
}
