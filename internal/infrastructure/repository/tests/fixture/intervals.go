package fixture

import (
	"context"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"os"
	"time_app/infra/logger"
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

	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		logger.LoggerInstance.Error("Opening file error",
			zap.Error(err),
			zap.String("Filename", fmt.Sprintf("%v", filename)),
		)
	}
	defer file.Close()
	iter := jsoniter.Parse(jsoniter.ConfigFastest, file, 4096)
	if iter.WhatIsNext() != jsoniter.ArrayValue {
		logger.LoggerInstance.Error("Expected JSON array at start")
		panic("ITER ERROR")
	}

	if err != nil {
		logger.LoggerInstance.Error("Decode token user '[' error",
			zap.Error(err),
		)
	}

	batchSize := 100_000
	insertItems := make([]interface{}, 0, batchSize)

	resultSize := 2_800_000
	res := make([]model.Interval, 0, resultSize)
	for iter.ReadArray() {
		var item model.Interval
		rawBytes := iter.SkipAndReturnBytes()
		if err := jsoniter.Unmarshal(rawBytes, &item); err != nil {
			logger.LoggerInstance.Error("Decode item error",
				zap.Error(err),
				zap.String("Filename", filename),
			)
			continue
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Items: insertItems, Collection: collection}
			insertItems = insertItems[:0]
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}
	if iter.Error != nil {
		logger.LoggerInstance.Error("Error reading final token ']'",
			zap.Error(iter.Error),
		)
	}

	return res
}
