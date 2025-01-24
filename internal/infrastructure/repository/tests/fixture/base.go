package fixture

import (
	"context"
	"fmt"
	"log"
	"slices"
	"time_app/infra/logger"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func loadDataToDatabase[T any](context context.Context, itemList []T, collection *mongo.Collection, batchSize int) {
	for batch := range slices.Chunk(itemList, batchSize) {
		_, err := collection.InsertMany(context, convertToInterfaceSlice(batch))
		if err != nil {
			logger.LoggerInstance.Error("GetIntervals function error",
				zap.Error(err),
				zap.String("context", "insert in collection"),
				zap.String("Collection", fmt.Sprintf("%v", collection.Name())),
			)
		} else {
			log.Printf("Inserted %v items in collection %v", len(itemList), collection.Name())
		}
	}
}
