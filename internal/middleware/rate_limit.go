package middleware

import (
	"context"
	"strconv"
	"time"

	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(redis *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:ip:" + c.ClientIP()
		if userID := c.GetString(userIDKey); userID != "" {
			key = "rate_limit:user:" + userID
		}

		ctx := context.Background()
		current, err := redis.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}
		if current == 1 {
			_ = redis.Expire(ctx, key, window).Err()
		}
		if current > int64(limit) {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			response.Error(c, apperrors.New(429, "RATE_LIMIT_EXCEEDED", "Too many requests", nil))
			c.Abort()
			return
		}

		c.Next()
	}
}
