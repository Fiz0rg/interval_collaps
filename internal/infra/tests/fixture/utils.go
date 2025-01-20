package fixture

import (
	"context"
	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"
)

func WriteHeapProfile() {
	// Создаём файл для записи профиля памяти
	f, err := os.Create("heap.prof")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer f.Close()

	// Записываем профиль памяти в файл
	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal("could not write heap profile: ", err)
	}
	log.Println("Heap profile written to heap.prof")
}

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
