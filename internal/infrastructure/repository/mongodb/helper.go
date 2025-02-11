package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func updatePerformBulkWrite(ctx context.Context, collection *mongo.Collection, updates []mongo.WriteModel, errorChannel chan<- error) {
	if len(updates) > 0 {
		t := time.Now()
		bulkOpts := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, updates, bulkOpts)

		c := collection.Name()
		if err != nil {
			errorChannel <- fmt.Errorf("bulkWrite update error %v collection: %v", c, err)
		} else {
			log.Printf("COLLECTION %v UPDATED time = %v", collection.Name(), time.Since(t))
		}
	}
}

// func deletePerfomBulkWrite(ctx context.Context, collection *mongo.Collection, deletions []mongo.WriteModel, errorDeleteChannel chan error) {
// 	if len(deletions) > 0 {
// 		t := time.Now()
// 		bulkOpt := options.BulkWrite().SetOrdered(false)
// 		_, err := collection.BulkWrite(ctx, deletions, bulkOpt)

// 		c := collection.Name()
// 		if err != nil {
// 			errorDeleteChannel <- fmt.Errorf("BulkWrite delete %v collection error: %v", c, err)
// 		} else {
// 			log.Printf("COLLECTION %v DELETED time = %v", collection.Name(), time.Since(t))
// 		}
// 	}
// }
