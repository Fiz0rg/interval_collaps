package repository

import (
	"context"
	"sync"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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
	var wg sync.WaitGroup
	batchSize := 6_000
	updatesChanes := make(chan []mongo.WriteModel, 1)
	errorChanel := make(chan error, 1) // Отсутствует логгер - сделать логер и каналы ошибок

	wg.Add(1)
	go func() {
		defer wg.Done()
		for updateBatch := range updatesChanes {
			updatePerformBulkWrite(ctx, repo.collection, updateBatch, errorChanel)
		}
	}()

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
			updatesChanes <- updateTimeDay
			updateTimeDay = updateTimeDay[:0]
		}
	}
	updateItems = nil
	if len(updateTimeDay) > 0 {
		updatesChanes <- updateTimeDay
	}
	close(updatesChanes)
	close(errorChanel)
	wg.Wait()
}
