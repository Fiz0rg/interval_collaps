package repository

import (
	"context"
	"runtime"
	"sync"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type TimeDayRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

type TimeDayRepository interface {
	UpdateTimeDayCollection(context.Context, map[string]model.TimeDay)
}

func NewTimeDayRepository(db *db.Resource) TimeDayRepository {
	collection := db.DB.Collection("TimeDay")
	return &TimeDayRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *TimeDayRepositoryImpl) UpdateTimeDayCollection(
	ctx context.Context,
	updateItems map[string]model.TimeDay,
) {
	var wgUpdate sync.WaitGroup
	var wgError sync.WaitGroup

	workers := runtime.NumCPU()
	batchSize := 2000
	updateChanel := make(chan []mongo.WriteModel, workers)
	errorChanel := make(chan error, 2)

	for i := 0; i < workers; i++ {
		wgUpdate.Add(1)
		go func() {
			defer wgUpdate.Done()
			for updateBatch := range updateChanel {
				updatePerformBulkWrite(ctx, repo.collection, updateBatch, errorChanel)
			}
		}()
	}

	updateTimeDay := make([]mongo.WriteModel, 0, batchSize)
	for _, item := range updateItems {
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
			updateChanel <- updateTimeDay
			updateTimeDay = updateTimeDay[:0]
		}
	}

	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for errorItem := range errorChanel {
			logger.LoggerInstance.Error("Update TimeDay collection",
				zap.Error(errorItem),
			)
		}
	}()

	updateItems = nil
	if len(updateTimeDay) > 0 {
		updateChanel <- updateTimeDay
	}
	close(updateChanel)
	close(errorChanel)
	wgUpdate.Wait()
	wgError.Wait()
}
