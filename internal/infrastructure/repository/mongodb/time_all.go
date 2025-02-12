package repository

import (
	"context"
	"runtime"
	"sync"
	"time_app/infra/logger"
	"time_app/internal/dto"
	"time_app/internal/infrastructure/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type TimeAllRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

type TimeAllRepository interface {
	UpdateTimeAllCollection(context.Context, map[string]dto.UserCategoryDTO)
}

func NewTimeAllRepository(db *db.Resource) TimeAllRepository {
	collection := db.DB.Collection("TimeAll")
	return &TimeAllRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *TimeAllRepositoryImpl) UpdateTimeAllCollection(
	ctx context.Context,
	updateItems map[string]dto.UserCategoryDTO,
) {
	var wgUpdate sync.WaitGroup
	var wgError sync.WaitGroup

	workers := runtime.NumCPU()
	batchSize := 2_000
	updateChannel := make(chan []mongo.WriteModel, workers)
	errorChanel := make(chan error, 2)

	for i := 0; i < workers; i++ {
		wgUpdate.Add(1)
		go func() {
			defer wgUpdate.Done()
			for updateBatch := range updateChannel {
				updatePerformBulkWrite(ctx, repo.collection, updateBatch, errorChanel)
			}
		}()
	}

	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for errorItem := range errorChanel {
			logger.LoggerInstance.Error("Update TimeAll collection",
				zap.Error(errorItem),
			)
		}
	}()

	updateTimeAll := make([]mongo.WriteModel, 0, batchSize)
	for _, item := range updateItems {
		timeAllFilter := bson.M{
			"user_uuid":     item.UserUUID,
			"category_uuid": item.CategoryUUID,
		}
		update := bson.M{
			"$inc": bson.M{"time_total": item.TotalIntervalTime},
		}

		updateRequest := mongo.NewUpdateOneModel().SetFilter(timeAllFilter).SetUpdate(update).SetUpsert(true)
		updateTimeAll = append(updateTimeAll, updateRequest)

		if len(updateTimeAll) == batchSize {
			updateChannel <- updateTimeAll
			updateTimeAll = updateTimeAll[:0]
		}
	}
	updateItems = nil

	if len(updateTimeAll) > 0 {
		updateChannel <- updateTimeAll
	}

	close(updateChannel)
	wgUpdate.Wait()

	close(errorChanel)
	wgError.Wait()
}
