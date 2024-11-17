package mongodb

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time_app/app/repository"
	"time_app/app/repository/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func updateTimeDayCollection(
	ctx context.Context,
	wgUpdate *sync.WaitGroup,
	wgError *sync.WaitGroup,
	collection *mongo.Collection,
	intervals []model.Interval,
) {
	log.Print("TimeDAY START!")
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	intervals = SplitIntervals(intervals)

	batchSize := 3000
	updatesChanes := make(chan []mongo.WriteModel, 10)
	errorChanel := make(chan error, 10)
	log.Print("TimeDAY OPEN CHANNELS!")

	numUpdateWorkers := 2
	for i := 0; i < numUpdateWorkers; i++ {
		wgUpdate.Add(1)
		go func() {
			defer wgUpdate.Done()
			for updateBatch := range updatesChanes {
				updateTimeDayPerformBulkWrite(ctx, collection, updateBatch, errorChanel)
			}
		}()
	}

	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for err := range errorChanel {
			logger.Printf("Error, %v\n", err)
		}
	}()

	log.Print("TimeDAY INIT WORKER!")
	var updateTimeDay []mongo.WriteModel
	for _, item := range intervals {
		timeDayfilter := bson.M{
			"user_uuid":     item.UserUUID,
			"category_uuid": item.CategoryUUID,
			"time_day": bson.M{
				"$gte": item.StartedAt,
				"$lte": item.EndAt,
			},
		}
		update := bson.M{
			"$inc": bson.M{"time_total": *item.EndAt - item.StartedAt},
		}
		updateRequest := mongo.NewUpdateOneModel().SetFilter(timeDayfilter).SetUpdate(update).SetUpsert(true)
		updateTimeDay = append(updateTimeDay, updateRequest)

		if len(updateTimeDay) == batchSize {
			updatesChanes <- updateTimeDay
			updateTimeDay = nil
		}
	}
	log.Print("TimeDAY END FOR RANGE!")

	if len(updateTimeDay) > 0 {
		updatesChanes <- updateTimeDay
	}
	log.Print("TimeDAY DONE!")
	close(updatesChanes)
	wgUpdate.Wait()
	close(errorChanel)
}

func updateTimeDayPerformBulkWrite(ctx context.Context, collection *mongo.Collection, updates []mongo.WriteModel, errorChanel chan<- error) {
	if len(updates) > 0 {
		bulkOpts := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, updates, bulkOpts)
		if err != nil {
			errorChanel <- fmt.Errorf("bulk write err (timeday), %v", err)
		} else {
			fmt.Printf("Updated %d TimeDay by intervals (Bulk Write)\n", len(updates))
		}
	}
}
