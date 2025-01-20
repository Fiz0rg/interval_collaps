package repository

import (
	"log"
	_ "net/http/pprof"
	"time"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository"

	"go.mongodb.org/mongo-driver/mongo"
)

type TimeCollapsingRepositoryImpl struct {
	resource           *db.Resource
	intervalCollection *mongo.Collection
	timeAllCollection  *mongo.Collection
	timeDayCollection  *mongo.Collection
}

type TimeCollapsineRepository interface {
	TimeCalculation() error
}

func NewCountTimeRepository(resource *db.Resource) TimeCollapsineRepository {
	timeDayCollection := resource.DB.Collection("TimeDay")
	intervalCollection := resource.DB.Collection("Interval")
	timeAllCollection := resource.DB.Collection("TimeAll")
	countTimeRepo := &TimeCollapsingRepositoryImpl{
		resource:           resource,
		intervalCollection: intervalCollection,
		timeAllCollection:  timeAllCollection,
		timeDayCollection:  timeDayCollection,
	}
	return countTimeRepo
}

func (repo *TimeCollapsingRepositoryImpl) TimeCalculation() error {
	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()

	err := repo.intervalCollapsing(ctx)

	if err != nil {
		log.Printf("Err time collapsing, %v", err)
	}

	return nil
}
