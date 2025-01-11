package fixture

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"time_app/app/repository/model"
	"time_app/db"

	"go.mongodb.org/mongo-driver/bson"
)

func CreateOneInterval(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	category *model.Category,
	i *model.Interval,
) model.Interval {

	if user == nil || category == nil {
		panic("You have to provide correct params")
	}

	if i == nil {
		i = defaultInterval(user, category)
	}
	c := resource.DB.Collection("Interval")
	insert, err := c.InsertOne(ctx, i)
	if err != nil {
		log.Panicf("Cant create interval for test, %v", err)
	}
	filter := bson.M{"_id": insert.InsertedID}
	stmt := c.FindOne(ctx, filter)

	var res model.Interval
	err = stmt.Decode(&res)
	if err != nil {
		log.Printf("Interval DECODE error, %v", err)
	}
	return res
}

func defaultInterval(user *model.User, category *model.Category) *model.Interval {
	randmomInt := int64(rand.Intn(1000))
	timeNow := GetTimeNow()

	endAtTime := func() *int64 {
		if rand.Intn(2) == 0 {
			value := timeNow + randmomInt
			return &value
		}
		return nil
	}()

	return &model.Interval{
		UUID:         GenUUID(),
		UserUUID:     user.UUID,
		CategoryUUID: category.UUID,
		StartedAt:    timeNow - randmomInt,
		EndAt:        endAtTime,
	}
}

func CreateManyIntervals(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	categoryList *[]model.Category,
	amount *int,
	chn chan InsertJob,
) []model.Interval {
	if amount == nil {
		a := 4
		amount = &a
	}

	if user == nil {
		panic("You have to provide User")
	}
	collection := resource.DB.Collection("Interval")

	itemList := make([]interface{}, 0)
	res := make([]model.Interval, 0)

	for _, category := range *categoryList {
		for i := 0; i < *amount; i++ {
			obj := defaultInterval(user, &category)
			itemList = append(itemList, *obj)
			res = append(res, *obj)

			if len(itemList) == 100_000 {
				chn <- InsertJob{itemList, collection}
				itemList = []interface{}{}
			}
		}
	}

	if len(itemList) != 0 {
		chn <- InsertJob{itemList, collection}
	}
	itemList = nil
	return res
}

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

	batchSize := 100_000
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
	_, _ = decoder.Token()
	return res
}
