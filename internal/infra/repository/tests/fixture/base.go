package fixture

import (
	"context"
	"log"
	"slices"

	"go.mongodb.org/mongo-driver/mongo"
)

func loadDataToDatabase[T any](context context.Context, itemList []T, collection *mongo.Collection, batchSize int) {
	for batch := range slices.Chunk(itemList, batchSize) {
		_, err := collection.InsertMany(context, convertToInterfaceSlice(batch))
		if err != nil {
			log.Printf("(MAKE IT IN LOGGER NEXT) Err %v insert in collection %v", err, collection.Name())
		} else {
			log.Printf("Inserted %v items in collection %v", len(itemList), collection.Name())
		}
	}
}
