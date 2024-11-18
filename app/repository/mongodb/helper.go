package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func updatePerformBulkWrite(ctx context.Context, collection *mongo.Collection, updates []mongo.WriteModel, errorChannel chan<- error) {
	if len(updates) > 0 {
		bulkOpts := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, updates, bulkOpts)

		c := collection.Name()
		if err != nil {
			errorChannel <- fmt.Errorf("bulkWrite update error %v collection: %v", c, err)
		} else {
			fmt.Printf("Collection %v updates by %d intervals \n", c, len(updates))
		}
	}
}

func deletePerfomBulkWrite(ctx context.Context, collection *mongo.Collection, deletions []mongo.WriteModel, errorDeleteChannel chan error) {
	if len(deletions) > 0 {
		bulkOpt := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, deletions, bulkOpt)

		c := collection.Name()
		if err != nil {
			errorDeleteChannel <- fmt.Errorf("BulkWrite delete %v collection error: %v", c, err)
		} else {
			fmt.Printf("Completed delete for batch %v collection\n", c)
		}
	}
}
