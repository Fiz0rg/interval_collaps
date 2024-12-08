package model

type User struct {
	UUID  string `bson:"UUID"`
	NAME  string `bson:"NAME"`
	EMAIL string `bson:"EMAIL"`
}
