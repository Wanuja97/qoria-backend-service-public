package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	limiterLib "github.com/ulule/limiter/v3"
	memory "github.com/ulule/limiter/v3/drivers/store/memory"
	redisStore "github.com/ulule/limiter/v3/drivers/store/redis"

	"github.com/redis/go-redis/v9"
)

// NewRateLimiter returns a Gin middleware with rate limiting
func NewRateLimiter(limit int64, period time.Duration, redisClient *redis.Client) gin.HandlerFunc {
	var store limiterLib.Store

	if redisClient != nil {
		// Use shared Redis client
		s, err := redisStore.NewStoreWithOptions(redisClient, limiterLib.StoreOptions{
			Prefix:   "limiter_gin",
			MaxRetry: 3,
		})
		if err != nil {
			panic(err)
		}
		store = s
	} else {
		// Fallback in-memory
		store = memory.NewStore()
	}

	// Create custom rate with limit and period
	rate := limiterLib.Rate{
		Period: period,
		Limit:  limit,
	}

	limiter := limiterLib.New(store, rate)

	return func(c *gin.Context) {
		// Use IP as default key
		key := c.ClientIP()
		context, err := limiter.Get(c, key)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "rate limiter error"})
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.FormatInt(context.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(context.Remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(context.Reset, 10))

		if context.Reached {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests, please try again later",
			})
			return
		}

		c.Next()
	}
}
