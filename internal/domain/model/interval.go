package model

type Interval struct {
	UUID         string `bson:"uuid" json:"uuid"`
	UserUUID     string `bson:"user_uuid" json:"user_uuid"`
	CategoryUUID string `bson:"category_uuid" json:"category_uuid"`
	StartedAt    int64  `bson:"started_at" json:"started_at"`
	EndAt        *int64 `bson:"end_at,omitempty" json:"end_at,omitempty"`
}
