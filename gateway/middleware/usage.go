package middleware

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sentinel/gateway/config"
)

// UsageEntry holds the data captured per request for async storage.
type UsageEntry struct {
	APIKeyID  string
	Endpoint  string
	Tokens    int64
	Cost      float64
	IPAddress string
}

// UsageTracker middleware records request counts into Redis and queues a DB write.
// It must be called AFTER the proxy handler has set the usage context values.
func UsageTracker(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // run handler first so token/cost data is available

		keyID, _ := c.Get("api_key_id")
		if keyID == nil {
			return
		}
		apiKeyID := fmt.Sprintf("%v", keyID)
		ip := c.ClientIP()
		endpoint := c.FullPath()
		tokens, _ := c.Get("usage_tokens")
		cost, _ := c.Get("usage_cost")

		tokenCount, _ := tokens.(int64)
		costVal, _ := cost.(float64)

		// ── Redis counters (non-blocking) ─────────────────────────────────────
		pipe := rdb.Pipeline()
		ctx := context.Background()
		rpmKey := fmt.Sprintf("rpm:%s", apiKeyID)
		rphKey := fmt.Sprintf("rph:%s", apiKeyID)
		costKey := fmt.Sprintf("daily_cost:%s", apiKeyID)

		pipe.Incr(ctx, rpmKey)
		pipe.Expire(ctx, rpmKey, time.Minute)
		pipe.Incr(ctx, rphKey)
		pipe.Expire(ctx, rphKey, time.Hour)
		pipe.IncrByFloat(ctx, costKey, costVal)
		pipe.Expire(ctx, costKey, 24*time.Hour)
		if _, err := pipe.Exec(ctx); err != nil {
			log.Printf("redis usage counter error: %v", err)
		}

		// ── Async Postgres write ──────────────────────────────────────────────
		entry := UsageEntry{
			APIKeyID:  apiKeyID,
			Endpoint:  endpoint,
			Tokens:    tokenCount,
			Cost:      costVal,
			IPAddress: ip,
		}
		go writeUsageLog(pool, entry)
	}
}

func writeUsageLog(pool *pgxpool.Pool, e UsageEntry) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, `
		INSERT INTO usage_logs (api_key_id, endpoint, request_count, token_count, cost, ip_address)
		VALUES ($1, $2, 1, $3, $4, $5)`,
		e.APIKeyID, e.Endpoint, e.Tokens, e.Cost, e.IPAddress,
	)
	if err != nil {
		log.Printf("usage_log write error: %v", err)
	}
}
