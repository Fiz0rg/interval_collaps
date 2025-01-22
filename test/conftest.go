package test_config

import (
	"context"
	"fmt"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"time"
	"time_app/internal/infra/db"
	"time_app/internal/utils"
)

type config struct {
	Database DatabaseConfig
}

func LoadTestConfig() (*config, error) {
	rootDir := utils.GetRootDir()
	if rootDir == "" {
		rootDir = "."
	}

	envPath := filepath.Join(rootDir, "config", ".env")
	if err := godotenv.Load(envPath); err != nil {
		log.Panicf("ERROR GETTING ENV, %v", err)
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
		return nil, err
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}
	fmt.Println("Connected to MongoDB!")

	defer cancel()

	return &db.Resource{DB: client.Database(dbName)}, nil
}
