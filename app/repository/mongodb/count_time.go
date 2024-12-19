package mongodb

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"
	"time_app/app/repository"
	"time_app/db"

	"go.mongodb.org/mongo-driver/mongo"
)

type CountTimeRepositoryImpl struct {
	resource           *db.Resource
	intervalCollection *mongo.Collection
	timeAllCollection  *mongo.Collection
	timeDayCollection  *mongo.Collection
}

type CountTimeRepository interface {
	TimeCalculation() error
}

func NewCountTimeRepository(resource *db.Resource) CountTimeRepository {
	timeDayCollection := resource.DB.Collection("TimeDay")
	intervalCollection := resource.DB.Collection("Interval")
	timeAllCollection := resource.DB.Collection("TimeAll")
	countTimeRepo := &CountTimeRepositoryImpl{
		resource:           resource,
		intervalCollection: intervalCollection,
		timeAllCollection:  timeAllCollection,
		timeDayCollection:  timeDayCollection,
	}
	return countTimeRepo
}

func (repo *CountTimeRepositoryImpl) TimeCalculation() error {
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()

	err := repo.getIntervalRecords(ctx)

	if err != nil {
		log.Printf("Err time collapsing, %v", err)
	}

	return nil
}
