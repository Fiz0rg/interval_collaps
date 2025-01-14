package test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
	"time_app/app/repository"
	"time_app/app/repository/model"
	test_config "time_app/tests"
	
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
	// "time_app/app/repository/mongodb"
	// "github.com/stretchr/testify/assert"
)

type Model interface {
	model.User | model.Category | model.Interval
}

func loadJSONData[T Model](filePath string) ([]T, error) {
	var items []T

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	return items, nil
}

func convertToInterfaceSlice[T any](items []T) []interface{} {
	interfaceSlice := make([]interface{}, len(items))
	for i, item := range items {
		interfaceSlice[i] = item
	}
	return interfaceSlice
}

func loadToDB[T Model](ctx context.Context, collection *mongo.Collection, items []T, batchSize int) {
	for batch := range slices.Chunk(items, batchSize) {
		collection.InsertMany(ctx, convertToInterfaceSlice(batch))
		fmt.Printf("Insert size: %v\n", len(batch))
	}
}


func TestTimeNewCount(t *testing.T) {
	// User read
	users, err := loadJSONData[model.User]("timeappdb.User500_20_280_v2.json")
	if err != nil {
		fmt.Println("Error loading users:", err)
		return
	}
	fmt.Printf("Size users: %v\n", len(users))

	// Category read
	categories, err := loadJSONData[model.Category]("timeappdb.Category500_20_280_v2.json")
	if err != nil {
		fmt.Println("Error loading categories:", err)
		return
	}
	fmt.Printf("Size categories: %v\n", len(categories))

	// Interval read
	intervals, err := loadJSONData[model.Interval]("timeappdb.Interval500_20_280_v2.json")
	if err != nil {
		fmt.Println("Error loading intervals:", err)
		return
	}
	fmt.Printf("Size intervals: %v\n", len(intervals))


	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()

	db := test_config.TestDB
	// defer t.Cleanup(func() {
	// 	time.Sleep(10 * time.Microsecond)
	// 	test_config.CleanupTestData(db)
	// })

	require.NotNil(t, db, "Database connection should not be nil")

	fmt.Println("Cleanup start")
	test_config.CleanupTestData(db)
	fmt.Println("Cleanup end")

	// Load testdata
	fmt.Println("Load users:")
	loadToDB(ctx, db.DB.Collection("User"), users, 500)
	fmt.Println("Load categories:")
	loadToDB(ctx, db.DB.Collection("Category"), categories, 5000)
	fmt.Println("Load intervals:")
	loadToDB(ctx, db.DB.Collection("Interval"), intervals, 50_000)

	// // Work
	// countTimeRepo := mongodb.NewCountTimeRepository(db)
	// fmt.Println("Work start")
	// start := time.Now()
	// err = countTimeRepo.TimeCalculation()
	// duration := time.Since(start)
	// assert.NoError(t, err, "TimeCalculation method should be without errors")
	// fmt.Printf("Work end, time: %v\n", duration)
}