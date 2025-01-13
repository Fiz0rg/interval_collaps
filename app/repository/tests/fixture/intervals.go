package fixture

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time_app/app/repository/model"
	"time_app/db"
)

func CreateIntervalsFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.Interval {
	collection := db.DB.Collection("Interval")
	filename := "timeappdb.Interval500_20_280_v2.json"

	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		log.Printf("(MAKE IT IN LOGGER) error opening file %s: %v", filename, err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	_, err = decoder.Token()

	if err != nil {
		panic("(MAKE IT IN LOGGER) Decoder Token User")
	}

	batchSize := 50_000
	insertItems := make([]interface{}, 0, batchSize)

	resultSize := 2_800_000
	res := make([]model.Interval, 0, resultSize)
	for decoder.More() {
		var item model.Interval
		err = decoder.Decode(&item)
		if err != nil {
			log.Printf("(MAKE IT IN LOGGER) Decode file %v error", filename)
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Items: insertItems, Collection: collection}
			insertItems = insertItems[:0]
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}

	if _, err := decoder.Token(); err != nil {
		log.Printf("(MAKE IT IN LOGGER) Error reading final token: %v", err)
	}
	return res
}
