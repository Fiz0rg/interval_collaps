package fixture

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"log"
	"math/rand"
	"time_app/app/repository/model"
	"time_app/db"
)

func CreateOneTimeDay(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	category *model.Category,
	item *model.TimeDay,
) model.TimeDay {
	if user == nil || category == nil {
		panic("You have to provide correct params")
	}
	if item == nil {
		item = defaultTimeDay(user, category)
	}

	c := resource.DB.Collection("TimeDay")
	stmt, err := c.InsertOne(ctx, item)
	if err != nil {
		log.Printf("Insert TimeDay Error, %v", err)
	}

	filter := bson.M{"_id": stmt.InsertedID}
	created_obj := c.FindOne(ctx, filter)

	var res model.TimeDay
	err = created_obj.Decode(&res)
	if err != nil {
		log.Printf("Decode TimeDay Error, %v", err)
	}
	return res
}

func defaultTimeDay(user *model.User, category *model.Category) *model.TimeDay {
	return &model.TimeDay{
		UUID:         GenUUID(),
		UserUUID:     user.UUID,
		CategoryUUID: category.UUID,
		TimeDay:      GetTimeNow(),
		TimeTotal:    rand.Intn(1000),
	}
}

func CreateManyTimeDay(
	resource *db.Resource,
	ctx context.Context,
	userList *[]model.User,
	categoryList *[]model.Category,
	chn chan InsertJob,
) []model.TimeDay {
	if len(*userList) == 0 {
		panic("You have to provide User")
	}
	batchSize := 50_000
	itemList := make([]interface{}, 0, batchSize)
	res := make([]model.TimeDay, 0, 15_000_000)

	collection := resource.DB.Collection("TimeDay")

	indexItems := []string{"user_uuid", "category_uuid"}
	createIndex(collection, indexItems...)
	for _, user := range *userList {
		for _, category := range *categoryList {
			obj := defaultTimeDay(&user, &category)
			itemList = append(itemList, *obj)
			res = append(res, *obj)

			if len(itemList) == batchSize {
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
