package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

var (
	db          *sql.DB
	redisClient *redis.Client
)

// ErrNoRows aliases sql.ErrNoRows for internal query handling.
var ErrNoRows = sql.ErrNoRows

// Init opens PostgreSQL and Redis connections and verifies both services.
func Init(ctx context.Context, databaseURL, redisAddr, redisPassword string, redisDB int) error {
	if databaseURL == "" {
		databaseURL = DatabaseURLFromEnv()
	}
	if redisAddr == "" {
		redisAddr = envOrDefault("REDIS_ADDR", "localhost:6379")
	}

	openedDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open PostgreSQL connection: %w", err)
	}
	openedDB.SetMaxOpenConns(10)
	openedDB.SetMaxIdleConns(5)
	openedDB.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := openedDB.PingContext(pingCtx); err != nil {
		_ = openedDB.Close()
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	openedRedis := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     redisPassword,
		DB:           redisDB,
		PoolSize:     10,
		MinIdleConns: 2,
	})
	if err := openedRedis.Ping(pingCtx).Err(); err != nil {
		_ = openedRedis.Close()
		_ = openedDB.Close()
		return fmt.Errorf("connect to Redis: %w", err)
	}

	// Replace existing handles only after both dependencies are healthy.
	if db != nil {
		_ = db.Close()
	}
	if redisClient != nil {
		_ = redisClient.Close()
	}
	db = openedDB
	redisClient = openedRedis

	log.Println("Ledger connected to PostgreSQL")
	log.Println("Ledger connected to Redis")
	return nil
}

// Close releases PostgreSQL and Redis resources.
func Close() error {
	var firstErr error
	if redisClient != nil {
		if err := redisClient.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		redisClient = nil
	}
	if db != nil {
		if err := db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		db = nil
	}
	return firstErr
}

// DatabaseURLFromEnv returns DATABASE_URL or builds a local development DSN.
func DatabaseURLFromEnv() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}
	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	user := envOrDefault("DB_USER", "postgres")
	password := envOrDefault("DB_PASSWORD", "postgres")
	name := envOrDefault("DB_NAME", "cashcraft")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port, name)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// RedisConfigFromEnv returns Redis connection settings from environment variables.
func RedisConfigFromEnv() (addr, password string, database int) {
	addr = envOrDefault("REDIS_ADDR", "localhost:6379")
	password = os.Getenv("REDIS_PASSWORD")
	database, _ = strconv.Atoi(envOrDefault("REDIS_DB", "0"))
	return
}
