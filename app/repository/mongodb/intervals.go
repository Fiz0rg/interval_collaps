package mongodb

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sort"
	"sync"
	"time"
	"time_app/app/repository"
	"time_app/app/repository/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (repo *CountTimeRepositoryImpl) getIntervalRecords(ctx context.Context) error {
	t := time.Now()
	pipeline := FormPipeline()
	opts := options.Aggregate().SetBatchSize(int32(100_000))
	cursor, err := repo.intervalCollection.Aggregate(ctx, pipeline, opts)
	if err != nil {
		log.Printf("(MAKE IT IN LOGGER NEXT) Get interval method error, %v", err)
		return err
	}
	defer cursor.Close(ctx)

	var wg sync.WaitGroup
	workers := runtime.NumCPU() - 2
	batchChan := make(chan []model.Interval, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batchChan {
				intervalCollapsing(repo, ctx, batch)
			}
		}()
	}

	intervalBatch := make([]model.Interval, 0)
	reserveList := make([]model.Interval, 0)
	reserve := make([]model.Interval, 0)

	intervalBatchSize := 100_000

	for cursor.Next(ctx) {
		var interval model.Interval
		if err := cursor.Decode(&interval); err != nil {
			log.Printf("(MAKE IT IN LOGGER NEXT) Err decode, %v", err)
			continue
		}
		intervalBatch = append(intervalBatch, interval)

		if len(intervalBatch) == intervalBatchSize {
			intervalBatch, reserve = ExcludeOneInterval(intervalBatch)
			reserveList = append(reserveList, reserve...)
			batchChan <- intervalBatch
			reserve = nil
			intervalBatch = nil
		}
	}

	if len(intervalBatch) > 0 || len(reserveList) > 0 {
		intervalBatch = append(intervalBatch, reserveList...)
		intervalBatch, _ = ExcludeOneInterval(intervalBatch)
		batchChan <- intervalBatch
	}

	close(batchChan)
	wg.Wait()
	return nil
}

func ExcludeOneInterval(intervalBatch []model.Interval) ([]model.Interval, []model.Interval) {
	intervalMap := make(map[string][]model.Interval)
	reserve := make([]model.Interval, 0)
	for _, i := range intervalBatch {
		key := fmt.Sprintf("%v:%v", i.UserUUID, i.CategoryUUID)
		intervalMap[key] = append(intervalMap[key], i)
	}

	for key, value := range intervalMap {
		if len(value) == 1 {
			reserve = append(reserve, value...)
			delete(intervalMap, key)
		} else if len(value) > 1 {
			sort.Slice(value, func(i, j int) bool {
				return value[i].StartedAt < value[j].StartedAt
			})
			reserve = append(reserve, value[:len(value)-1]...)
			intervalMap[key] = value[:len(value)-1]
		}
	}

	res := make([]model.Interval, 0)
	for _, i := range intervalMap {
		res = append(res, i...)
	}

	return res, reserve
}

func deleteUnnecessaryIntervals(
	ctx context.Context,
	wgDelete *sync.WaitGroup,
	wgError *sync.WaitGroup,
	interval_collection *mongo.Collection,
	intervals []model.Interval,
) error {
	logger, logfile, err := repository.Logger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	}
	defer logfile.Close()

	deleteChannel := make(chan []mongo.WriteModel, 5)
	errorDeleteChannel := make(chan error, 10)

	numDeleteWorkers := 8
	for i := 0; i < numDeleteWorkers; i++ {
		wgDelete.Add(1)
		go func() {
			defer wgDelete.Done()
			for deleteBatch := range deleteChannel {
				deletePerfomBulkWrite(ctx, interval_collection, deleteBatch, errorDeleteChannel)
			}
		}()
	}
	wgError.Add(1)
	go func() {
		defer wgError.Done()
		for err := range errorDeleteChannel {
			logger.Printf("Error, %v\n", err)
		}
	}()

	batchSize := 100_000

	var deleteIntervals []mongo.WriteModel
	var uuidDelete []string
	for _, i := range intervals {
		uuidDelete = append(uuidDelete, i.UUID)

		if len(uuidDelete) == batchSize {
			filter := bson.M{"uuid": bson.M{"$in": uuidDelete}}
			stmt := mongo.NewDeleteManyModel().SetFilter(filter)
			deleteIntervals = append(deleteIntervals, stmt)
			deleteChannel <- deleteIntervals

			deleteIntervals = []mongo.WriteModel{}
			uuidDelete = []string{}

		}
	}
	if len(uuidDelete) > 0 {
		filter := bson.M{"uuid": bson.M{"$in": uuidDelete}}
		stmt := mongo.NewDeleteManyModel().SetFilter(filter)
		deleteIntervals = append(deleteIntervals, stmt)
	}

	if len(deleteIntervals) > 0 {
		deleteChannel <- deleteIntervals
	}

	close(deleteChannel)
	close(errorDeleteChannel)
	return nil
}

func SplitIntervals(intervals []model.Interval) []model.Interval {
	var subIntervals []model.Interval

	for _, i := range intervals {
		start := time.Unix(i.StartedAt, 0)
		end := time.Unix(*i.EndAt, 0)

		for current := start; current.Before(end); {
			endOfDay := time.Date(current.Year(), current.Month(), current.Day(), 23, 59, 59, 0, current.Location())
			if endOfDay.After(end) {
				endOfDay = end
			}
			i := model.Interval{
				UUID:         i.UUID,
				UserUUID:     i.UserUUID,
				CategoryUUID: i.CategoryUUID,
				StartedAt:    current.Unix(),
				EndAt:        repository.IntPtr(endOfDay.Unix()),
			}
			subIntervals = append(subIntervals, i)
			current = endOfDay.Add(time.Second)
		}
	}
	return subIntervals
}

func FormPipeline() mongo.Pipeline {
	pipeline := mongo.Pipeline{
		// Stage 1: EndAt != None
		{
			{Key: "$match", Value: bson.D{
				{Key: "end_at", Value: bson.D{{Key: "$ne", Value: nil}}},
			}},
		},
	}
	return pipeline
}
