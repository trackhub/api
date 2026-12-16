package mapper

import (
	"time"

	gormModel "github.com/trackhub/api/gorm/model"
	"github.com/trackhub/api/graph/model"
	graphModel "github.com/trackhub/api/graph/model"
	localeService "github.com/trackhub/api/service/locale"
	placeService "github.com/trackhub/api/service/place"
)

type PlaceMapper struct {
	ImageDetector placeService.ImageDetector
}

func (m *PlaceMapper) GormToGraph(p *gormModel.Place, locale *model.Locale) *graphModel.Place {
	var icon *string
	calculatedIcon, err := m.ImageDetector.DetectImage(int(p.Type))
	if err == nil {
		icon = &calculatedIcon
	}

	place := model.Place{
		ID:          p.ID,
		SlugOrID:    p.SlugOrId(),
		Slug:        p.Slug,
		Name:        localeService.PlaceName(p, locale),
		Description: &p.DescriptionEn,
		Attraction:  p.IsAttraction,
		Icon:        icon,
		Lat:         p.Lat,
		Lng:         p.Lng,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
		Images:      make([]*model.PlaceImage, 0, len(p.Images)),
	}
	for _, image := range p.Images {
		place.Images = append(place.Images, &model.PlaceImage{
			ID:       image.ID,
			PlaceID:  image.PlaceId,
			Filepath: image.Filepath,
		})
	}

	return &place
}
