package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const ipBlocklistTTL = 24 * time.Hour

// Security middleware checks if a key or IP has been blocked by the kill switch.
func Security(pool *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		ip := c.ClientIP()

		// ── IP blocklist check (Redis) ────────────────────────────────────────
		ipKey := fmt.Sprintf("blocked_ip:%s", ip)
		if blocked, _ := rdb.Exists(ctx, ipKey).Result(); blocked > 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "ip_blocked",
				"detail": "your IP has been blocked due to suspicious activity",
			})
			return
		}

		// ── Key status check (Postgres) ───────────────────────────────────────
		// The Sentinel key is passed by the proxy layer via Authorization header.
		sentinelKey := c.GetHeader("X-Sentinel-Key")
		if sentinelKey != "" {
			var status string
			err := pool.QueryRow(ctx,
				"SELECT status FROM api_keys WHERE id = $1", sentinelKey).Scan(&status)
			if err == nil && status != "active" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":  "key_" + status,
					"detail": fmt.Sprintf("API key is %s", status),
				})
				return
			}
		}

		c.Next()
	}
}

// BlockIP adds an IP to the Redis blocklist for 24 hours.
func BlockIP(rdb *redis.Client, ip string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	key := fmt.Sprintf("blocked_ip:%s", ip)
	return rdb.Set(ctx, key, 1, ipBlocklistTTL).Err()
}

// PauseKey sets an API key status to 'paused' in the database.
func PauseKey(pool *pgxpool.Pool, apiKeyID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx,
		"UPDATE api_keys SET status = 'paused' WHERE id = $1", apiKeyID)
	return err
}
