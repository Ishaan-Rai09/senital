package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sentinel/gateway/config"
)

// RateLimiter enforces per-key RPM, RPH, and daily cost limits stored in Redis.
func RateLimiter(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		keyID, exists := c.Get("api_key_id")
		if !exists {
			c.Next()
			return
		}
		apiKeyID := fmt.Sprintf("%v", keyID)

		// Fetch per-key limits from context (set during auth/key validation).
		rpmLimit := getInt64(c, "limit_rpm", cfg.DefaultRPM)
		rphLimit := getInt64(c, "limit_rph", cfg.DefaultRPH)
		dailyCostLimit := getFloat64(c, "limit_daily_cost", cfg.DefaultDailyCost)

		ctx := context.Background()

		// ── RPM check ─────────────────────────────────────────────────────────
		rpmKey := fmt.Sprintf("rpm:%s", apiKeyID)
		rpmVal, _ := rdb.Get(ctx, rpmKey).Result()
		rpm, _ := strconv.ParseInt(rpmVal, 10, 64)
		if rpm >= rpmLimit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate_limit_exceeded",
				"detail":      "requests per minute limit reached",
				"retry_after": "60s",
			})
			return
		}

		// ── RPH check ─────────────────────────────────────────────────────────
		rphKey := fmt.Sprintf("rph:%s", apiKeyID)
		rphVal, _ := rdb.Get(ctx, rphKey).Result()
		rph, _ := strconv.ParseInt(rphVal, 10, 64)
		if rph >= rphLimit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate_limit_exceeded",
				"detail":      "requests per hour limit reached",
				"retry_after": fmt.Sprintf("%ds", secondsUntilNextHour()),
			})
			return
		}

		// ── Daily cost check ──────────────────────────────────────────────────
		costKey := fmt.Sprintf("daily_cost:%s", apiKeyID)
		costVal, _ := rdb.Get(ctx, costKey).Result()
		cost, _ := strconv.ParseFloat(costVal, 64)
		if cost >= dailyCostLimit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "cost_limit_exceeded",
				"detail":      "daily cost limit reached",
				"retry_after": "tomorrow",
			})
			return
		}

		c.Next()
	}
}

func secondsUntilNextHour() int {
	now := time.Now()
	next := now.Truncate(time.Hour).Add(time.Hour)
	return int(time.Until(next).Seconds())
}

func getInt64(c *gin.Context, key string, fallback int64) int64 {
	if v, ok := c.Get(key); ok {
		if i, ok := v.(int64); ok {
			return i
		}
	}
	return fallback
}

func getFloat64(c *gin.Context, key string, fallback float64) float64 {
	if v, ok := c.Get(key); ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return fallback
}
