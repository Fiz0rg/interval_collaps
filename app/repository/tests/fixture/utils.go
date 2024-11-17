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
	items      []interface{}
	collection *mongo.Collection
}

func Worker(ctx context.Context, jobs <-chan InsertJob) {
	for job := range jobs {
		_, err := job.collection.InsertMany(ctx, job.items)
		if err != nil {
			log.Printf("ошибка, %v, при вставке в коллекцию, %v", err, job.collection.Name())
		} else {
			log.Printf("Inserted %d in collection %v", len(job.items), job.collection.Name())
		}
	}
}
