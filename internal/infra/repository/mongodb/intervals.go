package repository

import (
	"context"
	"log"
	"sync"
	"time_app/internal/domain/model"
	"time_app/internal/infra/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IntervalRepositoryImpl struct {
	resource   *db.Resource
	collection *mongo.Collection
}

type IntervalRepository interface {
	GetIntervals(ctx context.Context, intervalChan chan []model.Interval) error
	DeleteUnnecessaryIntervals(ctx context.Context, intervalsUUID []string) error
}

func NewIntervalRepository(db *db.Resource) IntervalRepository {
	collection := db.DB.Collection("Interval")
	return &IntervalRepositoryImpl{
		resource:   db,
		collection: collection,
	}
}

func (repo *IntervalRepositoryImpl) GetIntervals(ctx context.Context, intervalChan chan []model.Interval) error {
	pipeline := FormPipeline()
	batchSize := 100_000

	opts := options.Aggregate().SetBatchSize(int32(batchSize))
	cursor, err := repo.collection.Aggregate(ctx, pipeline, opts)
	if err != nil {
		log.Printf("Get interval method error: %v", err)
		return err
	}
	defer cursor.Close(ctx)

	var wg sync.WaitGroup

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
			intervalChan <- intervalBatch
			intervalBatch = intervalBatch[:0]
		}
	}

	if len(intervalBatch) > 0 {
		intervalChan <- intervalBatch
	}

	close(intervalChan)
	wg.Wait()

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return err
	}

	return nil
}

func (repo *IntervalRepositoryImpl) DeleteUnnecessaryIntervals(
	ctx context.Context,
	intervalsUUID []string,
) error {
	deleteChannel := make(chan []mongo.WriteModel, 5)
	errorChanel := make(chan error, 1) // Отсутствует логгер - сделать логер и каналы ошибок

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for deleteBatch := range deleteChannel {
			deletePerfomBulkWrite(ctx, repo.collection, deleteBatch, errorChanel)
		}
	}()

	if len(intervalsUUID) == 0 {
		return nil
	}

	filter := bson.M{"uuid": bson.M{"$in": intervalsUUID}}
	_, err := repo.collection.DeleteMany(ctx, filter)
	if err != nil {
		log.Printf("(MAKE IT IN LOGGER) Delete interval method error: %v", err)
	}

	close(deleteChannel)
	wg.Wait()
	return nil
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
