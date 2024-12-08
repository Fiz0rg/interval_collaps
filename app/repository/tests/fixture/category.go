package fixture

import (
	"context"
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson"
	"log"
	"math/rand"
	"time_app/app/repository/model"
	"time_app/db"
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
			channel <- InsertJob{collection: collection, items: itemList}
			itemList = []interface{}{}
		}
	}
	if len(itemList) != 0 {
		channel <- InsertJob{collection: collection, items: itemList}
	}
	itemList = nil

	return res

}

func CreateCategoryFromJSON(
	resource *db.Resource,
	chn chan InsertJob,
	fileData []byte,
) []model.Category {
	var categories []interface{}
	err := json.Unmarshal(fileData, &categories)
	if err != nil {
		log.Printf("Err unmarshal category fixture, %v", err)
		return nil
	}

	collection := resource.DB.Collection("Category")
	processFileData(fileData, collection, 200_000, chn)

	var res []model.Category
	err = json.Unmarshal(fileData, &res)
	if err != nil {
		log.Printf("Err unmarshalling result, %v", err)
	}
	log.Print("FINISHED CAT")
	return res
}
