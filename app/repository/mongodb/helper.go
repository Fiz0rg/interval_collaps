package mongodb

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
	"time_app/app/repository/model"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func intervalCollapsing(repo *CountTimeRepositoryImpl, ctx context.Context, intervals []model.Interval) {
	if len(intervals) == 0 {
		return
	}

	var wg sync.WaitGroup
	var wgErr sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		updateTimeAllCollection(ctx, &wg, &wgErr, repo.timeAllCollection, intervals)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		updateTimeDayCollection(ctx, &wg, &wgErr, repo.timeDayCollection, intervals)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		err := deleteUnnecessaryIntervals(ctx, &wg, &wgErr, repo.intervalCollection, intervals)
		if err != nil {
			log.Printf("Fail operation by deleteUnnecessaryIntervals, %v", err)
		}
	}()

	wg.Wait()
	wgErr.Wait()
}

func updatePerformBulkWrite(ctx context.Context, collection *mongo.Collection, updates []mongo.WriteModel, errorChannel chan<- error) {
	if len(updates) > 0 {
		t := time.Now()
		bulkOpts := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, updates, bulkOpts)

		c := collection.Name()
		if err != nil {
			errorChannel <- fmt.Errorf("bulkWrite update error %v collection: %v", c, err)
		}
		log.Printf("Time for update collection %v, %v", collection.Name(), time.Since(t))
	}
}

func deletePerfomBulkWrite(ctx context.Context, collection *mongo.Collection, deletions []mongo.WriteModel, errorDeleteChannel chan error) {
	if len(deletions) > 0 {
		bulkOpt := options.BulkWrite().SetOrdered(false)
		_, err := collection.BulkWrite(ctx, deletions, bulkOpt)

		c := collection.Name()
		if err != nil {
			errorDeleteChannel <- fmt.Errorf("BulkWrite delete %v collection error: %v", c, err)
		}
	}
}
