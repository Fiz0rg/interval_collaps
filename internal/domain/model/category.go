package model

type Category struct {
	POSITION *int   `bson:"POSITION"`
	UUID     string `bson:"uuid"`
	UserUUID string `bson:"user_uuid"`
	NAME     string `bson:"NAME"`
	ICON     string `bson:"ICON"`
	COLOR    string `bson:"COLOR"`
	ACTIVE   bool   `bson:"ACTIVE"`
}
