package dto

type UserCategoryDTO struct {
	UserUUID          string `bson:"user_uuid" json:"user_uuid"`
	CategoryUUID      string `bson:"category_uuid" json:"category_uuid"`
	TotalIntervalTime int64  `bson:"total_interval_time"`
}
