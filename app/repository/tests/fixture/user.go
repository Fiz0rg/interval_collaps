package fixture

import (
	"context"
	"encoding/json"
	"log"
	"time_app/app/repository/model"
	"time_app/db"

	"go.mongodb.org/mongo-driver/bson"
)

func CreateUser(
	resource *db.Resource,
	ctx context.Context,
) model.User {
	c := resource.DB.Collection("User")
	obj := model.User{
		UUID:  GenUUID(),
		NAME:  GenUUID(),
		EMAIL: "some@.com",
	}
	stmt, err := c.InsertOne(ctx, obj)
	if err != nil {
		log.Printf("Insert User ERROR, %v", err)
	}
	filter := bson.M{"_id": stmt.InsertedID}
	created_obj := c.FindOne(ctx, filter)

	var res model.User
	err = created_obj.Decode(&res)
	if err != nil {
		log.Printf("Decode User Error, %v", err)
	}
	return res
}

func CreateUserFromJSON(resource *db.Resource, chn chan InsertJob, fileData []byte) []model.User {

	var userList []interface{}
	err := json.Unmarshal(fileData, &userList)
	if err != nil {
		log.Printf("Err unmarshal userList fixture, %v", err)
		return nil
	}

	collection := resource.DB.Collection("User")
	processFileData(fileData, collection, 100_000, chn)

	var res []model.User
	err = json.Unmarshal(fileData, &res)
	if err != nil {
		log.Printf("Err unmarshalling result, %v", err)
	}
	log.Print("FINISHED USER")
	return res
}
