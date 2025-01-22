package fixture

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"
	"time_app/infra/logger"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func GetTimeNow() int64 {
	res := time.Now()
	return res.Unix()
}

func GenUUID() string {
	return uuid.New().String()
}

func genName() string {
	return gofakeit.Name()
}

func genString() string {
	return gofakeit.Letter()
}

type InsertJob struct {
	Items      []interface{}
	Collection *mongo.Collection
}

func Worker(ctx context.Context, jobs <-chan InsertJob) {
	for job := range jobs {
		_, err := job.Collection.InsertMany(ctx, job.Items)
		if err != nil {
			log.Printf("ошибка, %v, при вставке в коллекцию, %v", err, job.Collection.Name())
		} else {
			log.Printf("TEST interted in collection %v len = %v", job.Collection.Name(), len(job.Items))
		}
	}
}

func createIndex(collection *mongo.Collection, keys ...string) {
	logger := logger.GetLogger()
	indexModel := []mongo.IndexModel{}
	for _, key := range keys {
		k := bson.M{key: 1}
		indexModel = append(indexModel, mongo.IndexModel{Keys: k})
	}
	_, err := collection.Indexes().CreateMany(context.TODO(), indexModel)
	if err != nil {
		logger.Error("Create index error",
			zap.Error(err),
			zap.String("Collection", fmt.Sprintf("%v", collection.Name())),
		)
	}
}

func getFilePath(filename string) string {
	_, currentFilePath, _, _ := runtime.Caller(0)
	execDir := filepath.Dir(currentFilePath)
	filePath := filepath.Join(execDir, filename)

	return filePath
}

func convertToInterfaceSlice[T any](items []T) []interface{} {
	interfaceSlice := make([]interface{}, len(items))
	for i, item := range items {
		interfaceSlice[i] = item
	}
	return interfaceSlice
}
