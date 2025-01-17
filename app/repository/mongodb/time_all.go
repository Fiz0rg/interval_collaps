package mongodb

import (
	"context"
	"fmt"
	"sync"
	"time_app/app/repository"
	"time_app/app/repository/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func updateTimeAllCollection(
	ctx context.Context,
	wgUpdate *sync.WaitGroup,
	wgErr *sync.WaitGroup,
	collection *mongo.Collection,
	intervals []model.Interval,
) {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("(MAKE IT IN LOGGER NEXT) Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	userCategoryMap := make(map[string]model.UserCategoryDTO)

	for _, i := range intervals {
		key := i.UserUUID + i.CategoryUUID
		if item, exists := userCategoryMap[key]; exists {
			item.TotalIntervalTime += *i.EndAt - i.StartedAt
			userCategoryMap[key] = item

		} else {
			newItem := model.UserCategoryDTO{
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
			updatePerformBulkWrite(ctx, collection, updateBatch, errorUpdateChannel)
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
