package repository

import (
	"context"
	"fmt"
	"sync"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type TimeDayRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

type TimeDayRepository interface {
	updateTimeDayCollection(context.Context, *sync.WaitGroup, *sync.WaitGroup, *mongo.Collection, []model.Interval)
}

func NewTimeDayRepository(db *db.Resource) TimeDayRepository {
	collection := db.DB.Collection("TimeDay")
	return &TimeDayRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *TimeDayRepositoryImpl) updateTimeDayCollection(
	ctx context.Context,
	wgUpdate *sync.WaitGroup,
	wgError *sync.WaitGroup,
	collection *mongo.Collection,
	intervals []model.Interval,
) {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("MAKE IT IN LOGGER) Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	batchSize := 6_000
	updatesChanes := make(chan []mongo.WriteModel, 10)
	errorChanel := make(chan error, 10)

	wgUpdate.Add(1)
	go func() {
		defer wgUpdate.Done()
		for updateBatch := range updatesChanes {
			updatePerformBulkWrite(ctx, collection, updateBatch, errorChanel)
		}
	}()

	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for err := range errorChanel {
			logger.Printf("(MAKE IT IN LOGGER) Error, %v\n", err)
		}
	}()

	truncateToDay := func(ts int64) int64 {
		return ts - ts%(24*60*60)
	}

	userTimeDays := make(map[string]model.TimeDay)
	for _, interval := range intervals {
		t := time.Unix(interval.StartedAt, 0)
		year, month, day := t.Date()
		key := fmt.Sprintf("%v:%v:%v", interval.UserUUID, interval.CategoryUUID, truncateToDay(interval.StartedAt))

		if item, exist := userTimeDays[key]; exist {
			item.TimeTotal += int(*interval.EndAt - interval.StartedAt)
			userTimeDays[key] = item
		} else {
			td := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			timeDay := td.Unix()
			newItem := model.TimeDay{
				UserUUID:     interval.UserUUID,
				CategoryUUID: interval.CategoryUUID,
				TimeDay:      timeDay,
				TimeTotal:    int(*interval.EndAt - interval.StartedAt),
			}
			userTimeDays[key] = newItem
		}
	}
	updateTimeDay := make([]mongo.WriteModel, 0, batchSize)
	for _, item := range userTimeDays {
		filter := bson.M{
			"user_uuid":     item.UserUUID,
			"category_uuid": item.CategoryUUID,
			"time_day":      item.TimeDay,
		}
		update := bson.M{
			"$inc": bson.M{"time_total": item.TimeTotal},
		}
		updateRequest := mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update).SetUpsert(true)
		updateTimeDay = append(updateTimeDay, updateRequest)

		if len(updateTimeDay) == batchSize {
			updatesChanes <- updateTimeDay
			updateTimeDay = updateTimeDay[:0]
		}
	}
	userTimeDays = nil
	if len(updateTimeDay) > 0 {
		updatesChanes <- updateTimeDay
	}
	defer close(updatesChanes)
	defer close(errorChanel)
}
