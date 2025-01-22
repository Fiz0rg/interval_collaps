package repository

import (
	"context"
	"sync"
	"time_app/internal/dto"
	"time_app/internal/infrastructure/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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
	var wg sync.WaitGroup
	batchSize := 10_000
	updatesChannel := make(chan []mongo.WriteModel, 1)
	errorChanel := make(chan error, 1) // Отсутствует логгер - сделать логер и каналы ошибок

	wg.Add(1)
	go func() {
		defer wg.Done()
		for updateBatch := range updatesChannel {
			updatePerformBulkWrite(ctx, repo.collection, updateBatch, errorChanel)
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
			updatesChannel <- updateTimeAll
			updateTimeAll = updateTimeAll[:0]
		}
	}
	updateItems = nil

	if len(updateTimeAll) > 0 {
		updatesChannel <- updateTimeAll
	}
	defer close(updatesChannel)
}
