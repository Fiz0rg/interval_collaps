package repository

import (
	"context"
	"fmt"
	"sync"
	"time_app/internal/domain/model"
	"time_app/internal/dto"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type TimeAllRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

type TimeAllRepository interface {
	updateTimeAllCollection(context.Context, *sync.WaitGroup, *sync.WaitGroup, []model.Interval)
}

func NewTimeAllRepository(db *db.Resource) TimeAllRepository {
	collection := db.DB.Collection("TimeAll")
	return &TimeAllRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *TimeAllRepositoryImpl) updateTimeAllCollection(
	ctx context.Context,
	wgUpdate *sync.WaitGroup,
	wgErr *sync.WaitGroup,
	intervals []model.Interval,
) {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("(MAKE IT IN LOGGER NEXT) Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	userCategoryMap := make(map[string]dto.UserCategoryDTO)

	for _, i := range intervals {
		key := i.UserUUID + i.CategoryUUID
		if item, exists := userCategoryMap[key]; exists {
			item.TotalIntervalTime += *i.EndAt - i.StartedAt
			userCategoryMap[key] = item

		} else {
			newItem := dto.UserCategoryDTO{
				UserUUID:          i.UserUUID,
				CategoryUUID:      i.CategoryUUID,
				TotalIntervalTime: *i.EndAt - i.StartedAt,
			}
			userCategoryMap[key] = newItem
		}
	}
	batchSize := 10_000
	updatesChannel := make(chan []mongo.WriteModel, 3)
	errorUpdateChannel := make(chan error, 10)

	wgErr.Add(1)
	go func() {
		defer wgErr.Done()
		for err := range errorUpdateChannel {
			logger.Printf("(MAKE IT IN LOGGER NEXT) Error, %v\n", err)
		}
	}()

	wgUpdate.Add(1)
	go func() {
		defer wgUpdate.Done()
		for updateBatch := range updatesChannel {
			updatePerformBulkWrite(ctx, repo.collection, updateBatch, errorUpdateChannel)
		}
	}()

	updateTimeAll := make([]mongo.WriteModel, 0, batchSize)
	for _, item := range userCategoryMap {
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
			updatesChannel <- updateTimeAll
			updateTimeAll = updateTimeAll[:0]
		}
	}
	userCategoryMap = nil

	if len(updateTimeAll) > 0 {
		updatesChannel <- updateTimeAll
	}
	defer close(updatesChannel)
	defer close(errorUpdateChannel)
}
