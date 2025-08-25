package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client
var ctx = context.Background()

func InitRedis(redisAddr string) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr: redisAddr, // e.g. "localhost:6379"
		DB:   0,
	})

	// Ping to check connection
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("❌ Failed to connect to Redis: %v", err))
	}

	fmt.Println("✅ Connected to Redis at", redisAddr)
}
