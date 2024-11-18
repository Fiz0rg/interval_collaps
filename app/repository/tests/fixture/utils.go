package fixture

import (
	"context"
	"log"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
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

func createIndex(collection *mongo.Collection, keys ...string) {
	indexModel := []mongo.IndexModel{}
	for _, key := range keys {
		k := bson.M{key: 1}
		indexModel = append(indexModel, mongo.IndexModel{Keys: k})
	}
	_, err := collection.Indexes().CreateMany(context.TODO(), indexModel)
	if err != nil {
		log.Printf("Create index error, %v, in collection, %v", err, collection)
	}
}
