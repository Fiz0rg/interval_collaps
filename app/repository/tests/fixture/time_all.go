package fixture

import (
	"context"
	// "go.mongodb.org/mongo-driver/bson"
	// "log"
	"math/rand"
	"time_app/app/repository/model"
	"time_app/db"
)

// func CreateOneTimeAll(
// 	resource *db.Resource,
// 	ctx context.Context,
// 	category *model.Category,
// 	user *model.User,
// 	obj *model.TimeAll,
// ) model.TimeAll {

// 	if user == nil || category == nil {
// 		panic("You have to provide correct params")
// 	}

// 	c := resource.DB.Collection("TimeAll")
// 	if obj == nil {
// 		obj = defaultTimeAll(user, category)

// 	}
// 	stmt, err := c.InsertOne(ctx, obj)
// 	if err != nil {
// 		log.Printf("Insert TimeAll ERROR, %v", err)
// 	}

// 	fltr := bson.M{"_id": stmt.InsertedID}
// 	created_obj := c.FindOne(ctx, fltr)

// 	var res model.TimeAll
// 	err = created_obj.Decode(&res)
// 	if err != nil {
// 		log.Printf("Decode TimeAll ERROR, %v", err)
// 	}
// 	return res
// }

func defaultTimeAll(user *model.User, category *model.Category) *model.TimeAll {
	t := model.TimeAll{
		UUID:         GenUUID(),
		UserUUID:     user.UUID,
		CategoryUUID: category.UUID,
		TimeTotal:    int64(rand.Intn(1000)),
	}
	return &t
}

func CreateManyTimeAll(
	resource *db.Resource,
	ctx context.Context,
	userList *[]model.User,
	categoryList *[]model.Category,
	chn chan InsertJob,
) []model.TimeAll {
	if len(*userList) == 0 {
		panic("You have to provide User")
	}

	batchSize := 100_000
	itemList := make([]interface{}, 0, batchSize)
	res := make([]model.TimeAll, 0, (len(*userList) * len(*categoryList)))
	collection := resource.DB.Collection("TimeAll")

	indexItems := []string{"user_uuid", "category_uuid"}
	createIndex(collection, indexItems...)
	for _, user := range *userList {
		for _, category := range *categoryList {
			obj := defaultTimeAll(&user, &category)
			itemList = append(itemList, *obj)
			res = append(res, *obj)

			if len(itemList) == batchSize {
				chn <- InsertJob{itemList, collection}
				itemList = itemList[:0]
			}
		}
	}
	if len(itemList) != 0 {
		chn <- InsertJob{itemList, collection}
	}
	itemList = nil
	return res
}
