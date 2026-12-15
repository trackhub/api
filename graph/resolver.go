package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"

	"github.com/trackhub/api/gorm/repository"
	"github.com/trackhub/api/service/mapper"
	placeService "github.com/trackhub/api/service/place"
)

type Resolver struct {
	DB *gorm.DB
}

func (r Resolver) TrackRepository() *repository.TrackRepository {
	return repository.NewTrackRepository(r.DB)
}

func (r Resolver) PlaceRepository() *repository.PlaceRepository {
	return repository.NewPlaceRepository(r.DB)
}

func (r Resolver) PlaceImageDetector() placeService.ImageDetector {
	return placeService.ImageDetector{}
}

func (r Resolver) TrackImageRepository() *repository.TrackImageRepository {
	return repository.NewTrackImageRepository(r.DB)
}

func (r Resolver) PlaceImageRepository() *repository.PlaceImageRepository {
	return repository.NewPlaceImageRepository(r.DB)
}

func (r Resolver) PlaceMapper() *mapper.PlaceMapper {
	return &mapper.PlaceMapper{
		ImageDetector: r.PlaceImageDetector(),
	}
}

func InitDB(user string, pass string, database string, host string) *gorm.DB {
	db, err := gorm.Open(
		mysql.Open(
			fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, pass, host, database),
		),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		},
	)

	if err != nil {
		panic("unable to connect to db")
	}
	if err := db.Use(tracing.NewPlugin(tracing.WithoutMetrics(), tracing.WithoutQueryVariables())); err != nil {
		log.Printf("unable to initialize database tracing; continuing without tracing: %v", err)
	}

	return db
}
