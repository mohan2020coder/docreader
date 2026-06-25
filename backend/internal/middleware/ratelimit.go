package middleware

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/pkg/responses"
)

func RateLimiter(rdb *redis.Client, cfg *config.RateLimitConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !cfg.Enabled {
			return c.Next()
		}

		ctx := context.Background()
		identifier := c.IP()

		if userID := GetUserID(c); userID != "" {
			identifier = "user:" + userID
		}

		key := "ratelimit:" + identifier + ":" + strconv.Itoa(cfg.Window)
		now := time.Now().Unix()
		windowStart := now - int64(cfg.Window)

		pipe := rdb.Pipeline()
		pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))
		count := pipe.ZCard(ctx, key)
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
		pipe.Expire(ctx, key, time.Duration(cfg.Window)*time.Second)
		_, err := pipe.Exec(ctx)
		if err != nil {
			return c.Next()
		}

		if count.Val() >= int64(cfg.Limit) {
			return responses.TooManyRequests(c, "Rate limit exceeded. Please try again later.")
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(cfg.Limit))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(cfg.Limit-int(count.Val())-1))

		return c.Next()
	}
}
