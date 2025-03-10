package test_config

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"time_app/infra/logger"
	"time_app/internal/infrastructure/db"
	"time_app/internal/utils"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type config struct {
	Database DatabaseConfig
}

func LoadTestConfig() (*config, error) {

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		logger.LoggerInstance.Error("Failed to get caller information", zap.String("Function", "LoadTestConfig"))
	}

	rootDir := utils.GetFullFilePath(filename)
	if rootDir == "" {
		rootDir = "."
	}
	envPath := filepath.Join(rootDir, "config", ".env")
	log.Printf("ENV PATH %v", envPath)
	if err := godotenv.Load(envPath); err != nil {
		logger.LoggerInstance.Panic("Getting ENV error",
			zap.Error(err),
		)
	}

	return &config{
		Database: loadDatabaseConfig(),
	}, nil
}

type DatabaseConfig struct {
	MONGODB_HOST     string
	MONGODB_PORT     string
	MONGODB_DATABASE string
	MONGODB_USERNAME string
	MONGODB_PASSWORD string
}

func loadDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		MONGODB_HOST:     os.Getenv("MONGODB_HOST"),
		MONGODB_PORT:     os.Getenv("MONGODB_PORT"),
		MONGODB_DATABASE: os.Getenv("MONGODB_DATABASE"),
		MONGODB_USERNAME: os.Getenv("MONGODB_USERNAME"),
		MONGODB_PASSWORD: os.Getenv("MONGODB_PASSWORD"),
	}
}

func allNotEmpty(values ...string) bool {
	for _, v := range values {
		if v == "" {
			return false
		}
	}
	return true
}

func TestInitResource() (*db.Resource, error) {
	config, err_conf := LoadTestConfig()
	if err_conf != nil {
		log.Printf("Something wrong with config, %v", err_conf)
		logger.LoggerInstance.Error("Config error",
			zap.String("context", "TestInitResource"),
		)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

	dbName := config.Database.MONGODB_DATABASE
	dbPort := config.Database.MONGODB_PORT
	dbHost := config.Database.MONGODB_HOST
	dbUSERNAME := url.QueryEscape(config.Database.MONGODB_USERNAME)
	dbPASSWORD := url.QueryEscape(config.Database.MONGODB_PASSWORD)

	authData := ""
	if allNotEmpty(dbPASSWORD, dbUSERNAME) {
		authData = fmt.Sprintf("%v:%v@", dbUSERNAME, dbPASSWORD)
	}

	URI := fmt.Sprintf("mongodb://%s%s:%s/authSource=%s&retryWrites=true&w=majority", authData, dbHost, dbPort, dbName)
	clientOpts := options.Client().ApplyURI(URI)

	client, err := mongo.Connect(ctx, clientOpts)

	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
		logger.LoggerInstance.Error("Failed to connect to MongoDB",
			zap.Error(err),
		)
		return nil, err
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		logger.LoggerInstance.Error("Failed to ping to MongoDB",
			zap.Error(err),
		)
	}
	fmt.Println("Connected to MongoDB!")

	defer cancel()

	return &db.Resource{DB: client.Database(dbName)}, nil
}
