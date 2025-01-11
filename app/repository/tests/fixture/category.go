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

func CreateOneCategory(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	category *model.Category,
) model.Category {
	if user == nil {
		panic("User not provided")
	}

	if category == nil {
		pos := int(1)
		active := true
		obj := defaultCategory(*user, &pos, &active)
		category = &obj
	}

	c := resource.DB.Collection("Category")
	stmt, err := c.InsertOne(ctx, category)
	if err != nil {
		log.Printf("Insert Category Error, %v", err)
	}

	filter := bson.M{"_id": stmt.InsertedID}
	created_obj := c.FindOne(ctx, filter)

	var res model.Category
	err = created_obj.Decode(&res)
	if err != nil {
		log.Printf("Decode User Error, %v", err)
	}
	return res
}

func defaultCategory(user model.User, pos *int, active *bool) model.Category {

	if active == nil {
		active = func() *bool {
			b := rand.Intn(2) == 0
			return &b
		}()
	}
	if pos == nil {
		pos = new(int)
		*pos = rand.Intn(1000)
	}

	obj := model.Category{
		UUID:     GenUUID(),
		UserUUID: user.UUID,
		NAME:     genName(),
		ICON:     genString(),
		COLOR:    genString(),
		POSITION: pos,
		ACTIVE:   *active,
	}
	return obj
}

func CreateManyCategories(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	amount *int,
	channel chan<- InsertJob,
) []model.Category {
	if user == nil {
		panic("User not provided")
	}
	if amount == nil {
		a := 4
		amount = &a
	}

	collection := resource.DB.Collection("Category")
	batchSize := 10_000

	res := make([]model.Category, 0)
	itemList := make([]interface{}, 0)
	for i := 0; i < *amount; i++ {
		pos := int(i)
		category := defaultCategory(*user, &pos, nil)
		itemList = append(itemList, category)
		res = append(res, category)

		if len(itemList) == batchSize {
			channel <- InsertJob{Collection: collection, Items: itemList}
			itemList = []interface{}{}
		}
	}
	if len(itemList) != 0 {
		channel <- InsertJob{Collection: collection, Items: itemList}
	}
	itemList = nil

	return res

}

func CreateCategoriesFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.Category {
	collection := db.DB.Collection("Category")
	filename := "timeappdb.Category500_20_280_v2.json"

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

	batchSize := 10_000
	res := make([]model.Category, 0, batchSize)
	insertItems := make([]interface{}, 0, batchSize)

	for decoder.More() {
		var item model.Category
		err = decoder.Decode(&item)
		if err != nil {
			log.Printf("(MAKE IT IN LOGGER) Decode file %v error", filename)
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Collection: collection, Items: insertItems}
			insertItems = insertItems[:0]
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}
	_, _ = decoder.Token()
	return res
}
