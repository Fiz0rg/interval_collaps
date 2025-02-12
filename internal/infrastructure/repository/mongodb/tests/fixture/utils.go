package fixture

import (
	"context"
	"log"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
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

func Worker(ctx context.Context, job InsertJob) {

	_, err := job.Collection.InsertMany(ctx, job.Items)
	if err != nil {
		log.Printf("ошибка, %v, при вставке в коллекцию, %v", err, job.Collection.Name())
	} else {
		log.Printf("TEST interted in collection %v len = %v", job.Collection.Name(), len(job.Items))
	}

}

func convertToInterfaceSlice[T any](items []T) []interface{} {
	interfaceSlice := make([]interface{}, len(items))
	for i, item := range items {
		interfaceSlice[i] = item
	}
	return interfaceSlice
}

func toInterfaces[T any](items []T) []interface{} {
	res := make([]interface{}, len(items))

	for i, v := range items {
		res[i] = v
	}
	return res
}
