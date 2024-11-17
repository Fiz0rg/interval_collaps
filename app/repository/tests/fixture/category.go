package fixture

import (
	"context"
	"log"
	"sync"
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
		obj := model.Category{
			UUUID:    GenUUID(),
			UserUUID: user.NAME,
			NAME:     genName(),
			ICON:     genString(),
			COLOR:    genString(),
			ACTIVE:   true,
			POSITION: &pos,
		}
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

func CreateManyCategories(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	amount *int,
	wg *sync.WaitGroup,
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

	res := make([]model.Category, *amount)
	itemList := make([]interface{}, batchSize)
	for i := 0; i < *amount; i++ {
		pos := int(i)
		category := model.Category{
			UUUID:    GenUUID(),
			UserUUID: user.NAME,
			NAME:     genName(),
			ICON:     genString(),
			COLOR:    genString(),
			ACTIVE:   true,
			POSITION: &pos,
		}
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
