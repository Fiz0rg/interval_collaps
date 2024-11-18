package mongodb

import (
	"log"
	"sync"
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
	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()

	t := time.Now()
	intervals := repo.getIntervalRecords(ctx)
	log.Printf("HERE WE GO, %v", time.Since(t))

	var wgUpdate sync.WaitGroup
	var wgErr sync.WaitGroup
	wgUpdate.Add(2)
	go func() {
		defer wgUpdate.Done()
		updateTimeAllCollection(ctx, &wgUpdate, &wgErr, repo.timeAllCollection, intervals)
	}()

	go func() {
		defer wgUpdate.Done()
		updateTimeDayCollection(ctx, &wgUpdate, &wgErr, repo.timeDayCollection, intervals)
	}()

	wgUpdate.Wait()
	var wgDelete sync.WaitGroup
	d := deleteUnnecessaryIntervals(ctx, &wgDelete, &wgErr, repo.intervalCollection, intervals)
	if d != nil {
		log.Panicf("Fail operation by deleteUnnecessaryIntervals, %v", d)
	}
	wgDelete.Wait()
	wgErr.Wait()

	return nil
}
