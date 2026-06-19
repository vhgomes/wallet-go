package config

import (
	"os"

	"github.com/vhgomes/wallet-go/pkg/database"
	"github.com/vhgomes/wallet-go/pkg/logging"
	"github.com/vhgomes/wallet-go/pkg/redis"
	"github.com/vhgomes/wallet-go/pkg/sqs"
)

type Config struct {
	Redis    *redis.RedisClient
	SQS      *sqs.SQSClient
	Database *database.PostgresDB
}

func NewConfig() *Config {
	logging.Info("Loading config")

	cfg := &Config{
		Redis:    redisInit(),
		SQS:      sqsInit(),
		Database: dbInit(),
	}

	if err := cfg.validate(); err != nil {
		logging.Error("Config validation failed", err)
		return nil
	}

	logging.Info("Config loaded successfully")
	logging.InfoStruct("cfg", cfg)
	return cfg
}

func dbInit() *database.PostgresDB {
	logging.Info("Inicializing database")

	dbClient, err := database.NewPostgresDB(
		os.Getenv("DB_TYPE"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
	)
	if err != nil {
		logging.Error("Failed to create PostgreSQL client", err)
		return nil
	}

	logging.Info("DB initialization completed")
	return dbClient
}

func redisInit() *redis.RedisClient {
	logging.Info("Inicializing Redis")

	redisClient, err := redis.NewClient(os.Getenv("REDIS_ADDR"))
	if err != nil {
		logging.Error("Failed to create Redis client", err)
		return nil
	}

	logging.Info("Redis initialization completed")
	return redisClient
}

func sqsInit() *sqs.SQSClient {
	logging.Info("Inicializing SQS")

	sqsClient, err := sqs.NewClient(
		os.Getenv("SQS_QUEUE_URL"),
		os.Getenv("SQS_REGION"),
		3,
	)
	if err != nil {
		logging.Error("Failed to create SQS client", err)
		return nil
	}

	logging.Info("SQS initialization completed")
	return sqsClient
}

func (c *Config) validate() error {
	logging.Info("Validating config")

	if c.Redis == nil {
		logging.Error("Redis client is nil", nil)
		return nil
	}
	if c.SQS == nil {
		logging.Error("SQS client is nil", nil)
		return nil
	}
	if c.Database == nil {
		logging.Error("Database client is nil", nil)
		return nil
	}

	logging.Info("Config validation successful")
	return nil
}
