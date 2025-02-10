package fixture

import (
	"context"
<<<<<<< HEAD
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"os"
	"time_app/infra/logger"
=======
	"sync"
	fileworker "time_app/infra/file_worker"
>>>>>>> easyjson_test
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"
)

func CreateArrangeIntervalList(ctx context.Context, db *db.Resource, categoryList []model.Category) []model.Interval {
	intervalList := make([]model.Interval, 0, len(categoryList)*2)
	for _, category := range categoryList {
		timeNow := GetTimeNow()
		endAt := int64(150)

		interval_1 := model.Interval{
			UUID:         GenUUID(),
			UserUUID:     category.UserUUID,
			CategoryUUID: category.UUID,
			StartedAt:    100,
			EndAt:        &endAt,
		}
		intervalList = append(intervalList, interval_1)

		interval_2 := model.Interval{
			UUID:         GenUUID(),
			UserUUID:     category.UserUUID,
			CategoryUUID: category.UUID,
			StartedAt:    timeNow,
			EndAt:        nil,
		}
		intervalList = append(intervalList, interval_2)
	}

	collection := db.DB.Collection("Interval")
	batchSize := 50_000
	loadDataToDatabase(ctx, intervalList, collection, batchSize)

	return intervalList
}

func CreateIntervalsFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.Interval {
	collection := db.DB.Collection("Interval")
	filename := "timeappdb.Interval500_20_280_v2.json"

	fw := fileworker.FileWorkerImpl[model.Interval]{}
	filepath, _ := fw.GetFilePath(filename)

	readChan := make(chan []model.Interval, 5)
	res := make([]model.Interval, 0, 700_000)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for batch := range readChan {
			insertChannel <- InsertJob{Collection: collection, Items: toInterfaces(batch)}
		}
	}()

	fw.Read(readChan, filepath)
	close(readChan)
	wg.Wait()
	return res
}
