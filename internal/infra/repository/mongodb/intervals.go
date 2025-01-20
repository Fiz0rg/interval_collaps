package repository

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IntervalRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

// Интерфейс для репозитория
type IntervalRepository interface {
	GetIntervals(ctx context.Context) error
	DeleteUnnecessaryIntervals(ctx context.Context, wgUpdate, wgErr *sync.WaitGroup, collection *mongo.Collection, intervals []model.Interval) error
}

// Конструктор для репозитория
func NewIntervalRepository(db *db.Resource) IntervalRepository {
	collection := db.DB.Collection("Interval")
	return &IntervalRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *IntervalRepositoryImpl) GetIntervals(ctx context.Context) error {
	// logger, logfile, err := repository.Logger()
	// if err != nil {
	// 	fmt.Printf("(MAKE IT IN LOGGER NEXT) Failed to initialize logger: %v\n", err)
	// }
	// defer logfile.Close()
	pipeline := FormPipeline()
	batchSize := 50_000

	opts := options.Aggregate().SetBatchSize(int32(batchSize))
	cursor, err := repo.collection.Aggregate(ctx, pipeline, opts)
	if err != nil {
		log.Printf("Get interval method error: %v", err)
		return err
	}
	defer cursor.Close(ctx)

	var wg sync.WaitGroup
	var wgErr sync.WaitGroup

	workers := 3
	batchChan := make(chan []model.Interval, 6)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batchChan {
				intervalCollapsing(repo, ctx, &wg, &wgErr, batch)
			}
		}()
	}
	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return err
	}

	intervalBatch := make([]model.Interval, 0, batchSize)
	for cursor.Next(ctx) {
		if err := cursor.Err(); err != nil {
			log.Printf("Cursor error: %v", err)
			return err
		}
		var interval model.Interval
		if err := cursor.Decode(&interval); err != nil {
			log.Printf("(MAKE IT IN LOGGER) Get interval method error: %v", err)
		}

		intervalBatch = append(intervalBatch, interval)

		if len(intervalBatch) == batchSize {
			batchChan <- intervalBatch
			intervalBatch = intervalBatch[:0]
		}
	}

	if len(intervalBatch) > 0 {
		batchChan <- intervalBatch
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return err
	}

	close(batchChan)
	wg.Wait()

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return err
	}

	return nil
}

func (repo *IntervalRepositoryImpl) DeleteUnnecessaryIntervals(
	ctx context.Context,
	wgDelete *sync.WaitGroup,
	wgError *sync.WaitGroup,
	interval_collection *mongo.Collection,
	intervals []model.Interval,
) error {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	deleteChannel := make(chan []mongo.WriteModel, 5)
	errorDeleteChannel := make(chan error, 10)

	wgDelete.Add(1)
	go func() {
		defer wgDelete.Done()
		for deleteBatch := range deleteChannel {
			deletePerfomBulkWrite(ctx, interval_collection, deleteBatch, errorDeleteChannel)
		}
	}()

	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for err := range errorDeleteChannel {
			logger.Printf("Error, %v\n", err)
		}
	}()

	batchSize := 100_000

	uuidDelete := make([]string, 0, batchSize)

	flushBatch := func() {
		if len(uuidDelete) == 0 {
			return
		}
		filter := bson.M{"uuid": bson.M{"$in": uuidDelete}}
		_, err := interval_collection.DeleteMany(ctx, filter)
		if err != nil {
			logger.Printf("Error deleting intervals: %v", err)
			errorDeleteChannel <- err
		}
		uuidDelete = uuidDelete[:0]
	}
	for _, i := range intervals {
		uuidDelete = append(uuidDelete, i.UUID)

		if len(uuidDelete) == batchSize {
			flushBatch()
		}
	}

	flushBatch()
	close(deleteChannel)
	close(errorDeleteChannel)
	return nil
}

// If the interval spans several days, we divide it by days.
func SplitIntervals(intervals []model.Interval) []model.Interval {
	var subIntervals []model.Interval

	for _, i := range intervals {
		start := time.Unix(i.StartedAt, 0)
		end := time.Unix(*i.EndAt, 0)

		for current := start; current.Before(end); {
			endOfDay := time.Date(current.Year(), current.Month(), current.Day(), 23, 59, 59, 0, current.Location())
			if endOfDay.After(end) {
				endOfDay = end
			}
			i := model.Interval{
				UUID:         i.UUID,
				UserUUID:     i.UserUUID,
				CategoryUUID: i.CategoryUUID,
				StartedAt:    current.Unix(),
				EndAt:        repository.IntPtr(endOfDay.Unix()),
			}
			subIntervals = append(subIntervals, i)
			current = endOfDay.Add(time.Second)
		}
	}
	return subIntervals
}

func FormPipeline() mongo.Pipeline {
	return mongo.Pipeline{
		{
			{Key: "$match", Value: bson.D{
				{Key: "end_at", Value: bson.D{{Key: "$ne", Value: nil}}},
			}},
		},
	}
}
