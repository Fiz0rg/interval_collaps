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
	interals []model.Interval,
) {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	userCategoryMap := make(map[string]model.UserCategory)

	for _, i := range interals {
		key := i.UserUUID + i.CategoryUUID
		if item, exists := userCategoryMap[key]; exists {
			item.TotalIntervalTime += (*i.EndAt - i.StartedAt)
			userCategoryMap[key] = item
		} else {
			newItem := model.UserCategory{
				UserUUID:          i.UserUUID,
				CategoryUUID:      i.CategoryUUID,
				TotalIntervalTime: *i.EndAt - i.StartedAt,
			}
			userCategoryMap[key] = newItem
		}
	}
	batchSize := 10_000
	updatesChannel := make(chan []mongo.WriteModel, 5)
	errorUpdateChannel := make(chan error, 10)

	wgErr.Add(1)
	go func() {
		defer wgErr.Done()
		for err := range errorUpdateChannel {
			logger.Printf("Error, %v\n", err)
		}
	}()

	numUpdateWorkers := 4
	for i := 0; i < numUpdateWorkers; i++ {
		wgUpdate.Add(1)
		go func() {
			defer wgUpdate.Done()
			for updateBatch := range updatesChannel {
				updatePerformBulkWrite(ctx, collection, updateBatch, errorUpdateChannel)
			}
		}()
	}

	var updateTimeAll []mongo.WriteModel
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
			updateTimeAll = nil
		}
	}

	if len(updateTimeAll) > 0 {
		updatesChannel <- updateTimeAll
	}
	close(updatesChannel)
	close(errorUpdateChannel)
}
