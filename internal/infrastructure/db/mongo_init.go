package db

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
	"time_app/config"
	"time_app/infra/logger"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type Resource struct {
	DB *mongo.Database
}

func InitResource(config *config.Config) (*Resource, error) {
	contextExpireSeconds, err := strconv.Atoi(config.Database.MONGODB_EXPIRE_SECONDS)
	if err != nil {
		logger.LoggerInstance.Error("Error convertation string to int",
			zap.Error(err),
		)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(contextExpireSeconds)*time.Second)
	defer cancel()
	dbName := config.Database.MONGODB_DATABASE
	dbHOST := config.Database.MONGODB_HOST
	dbPORT := config.Database.MONGODB_PORT
	dbUSERNAME := url.QueryEscape(config.Database.MONGODB_USERNAME)
	dbPASSWORD := url.QueryEscape(config.Database.MONGODB_PASSWORD)

	authData := ""
	if allNotEmpty(dbPASSWORD, dbUSERNAME) {
		authData = fmt.Sprintf("%v:%v@", dbUSERNAME, dbPASSWORD)
	}
	uriForm := fmt.Sprintf("mongodb://%s%s:%s/authSource=%s&retryWrites=true&w=majority", authData, dbHOST, dbPORT, dbName)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uriForm))

	if err != nil {
		logger.LoggerInstance.Error("Failed connection to MongoDB error",
			zap.Error(err),
		)
		return nil, err
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		logger.LoggerInstance.Error("Ping to MongoDB error",
			zap.Error(err),
		)
	}
	fmt.Println("Connected to MongoDB!")
	return &Resource{DB: client.Database(dbName)}, nil
}

func allNotEmpty(values ...string) bool {
	for _, v := range values {
		if v == "" {
			return false
		}
	}
	return true
}
