package config

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type AppConfig struct {
	*Config
	DB    *gorm.DB
	SQLDB *sql.DB
	Redis *redis.Client
}

func Initialize() (*AppConfig, error) {
	cfg := LoadConfig()

	// Initialize Database
	db, sqlDB, err := initDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize Redis
	redisClient := initRedis(cfg)

	return &AppConfig{
		Config: cfg,
		DB:     db,
		SQLDB:  sqlDB,
		Redis:  redisClient,
	}, nil
}

func initDatabase(cfg *Config) (*gorm.DB, *sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	gormConfig := &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Info),
		PrepareStmt: true,
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	// Connection Pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, sqlDB, nil
}

func initRedis(cfg *Config) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
		PoolSize: 10,
	})

	log.Println("Redis client initialized")
	return client
}

func (c *AppConfig) Close() {
	if c.SQLDB != nil {
		c.SQLDB.Close()
	}
	if c.Redis != nil {
		c.Redis.Close()
	}
}
