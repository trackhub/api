package locale

import (
	"testing"

	gormModel "github.com/trackhub/api/gorm/model"
	graphModel "github.com/trackhub/api/graph/model"
)

func TestPlaceName(t *testing.T) {
	bg := graphModel.LocaleBg
	en := graphModel.LocaleEn
	other := graphModel.Locale("fr")

	tests := []struct {
		name     string
		place    *gormModel.Place
		locale   *graphModel.Locale
		expected string
	}{
		{
			name:     "nil locale defaults to English",
			place:    &gormModel.Place{NameEn: "English Name", NameBg: "Bulgarian Name"},
			locale:   nil,
			expected: "English Name",
		},
		{
			name:     "bg locale returns Bulgarian",
			place:    &gormModel.Place{NameEn: "English Name", NameBg: "Bulgarian Name"},
			locale:   &bg,
			expected: "Bulgarian Name",
		},
		{
			name:     "en locale returns English",
			place:    &gormModel.Place{NameEn: "English Name", NameBg: "Bulgarian Name"},
			locale:   &en,
			expected: "English Name",
		},
		{
			name:     "bg locale with empty NameBg falls back to English",
			place:    &gormModel.Place{NameEn: "English Name", NameBg: ""},
			locale:   &bg,
			expected: "English Name",
		},
		{
			name:     "unknown non-en locale falls back to English",
			place:    &gormModel.Place{NameEn: "English Name", NameBg: "Bulgarian Name"},
			locale:   &other,
			expected: "English Name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlaceName(tt.place, tt.locale)
			if got == nil {
				t.Fatalf("expected %q, got nil", tt.expected)
			}
			if *got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, *got)
			}
		})
	}
}
