package repository

import (
	"context"
	"fmt"
	"time_app/infra/logger"
	"time_app/internal/domain/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func FilterIntervalsEqualPipeline(rawIntervalList []model.Interval) []model.Interval {
	res := make([]model.Interval, 0, len(rawIntervalList))
	for _, interval := range rawIntervalList {
		if interval.EndAt != nil {
			res = append(res, interval)
		}
	}
	return res
}

func CreateIndex(collection *mongo.Collection, keys ...string) {
	indexModel := []mongo.IndexModel{}
	for _, key := range keys {
		k := bson.M{key: 1}
		indexModel = append(indexModel, mongo.IndexModel{Keys: k})
	}
	_, err := collection.Indexes().CreateMany(context.TODO(), indexModel)
	if err != nil {
		logger.LoggerInstance.Error("Create index error",
			zap.Error(err),
			zap.String("Collection", fmt.Sprintf("%v", collection.Name())),
		)
	}
}
