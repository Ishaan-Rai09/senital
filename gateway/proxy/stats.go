package proxy

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// usageHandler returns aggregated usage stats for the last 24h.
func usageHandler(pool *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")

		// Try Redis cache (30s TTL).
		ctx := context.Background()
		cacheKey := "usage_summary:" + userID
		if cached, err := rdb.Get(ctx, cacheKey).Result(); err == nil {
			c.Data(http.StatusOK, "application/json", []byte(cached))
			return
		}

		rows, err := pool.Query(ctx, `
			SELECT
				ul.endpoint,
				SUM(ul.request_count)  AS requests,
				SUM(ul.token_count)    AS tokens,
				SUM(ul.cost)           AS cost,
				DATE_TRUNC('hour', ul.timestamp) AS hour
			FROM usage_logs ul
			JOIN api_keys  ak ON ak.id = ul.api_key_id
			WHERE ak.user_id = $1
			  AND ul.timestamp > NOW() - INTERVAL '24 hours'
			GROUP BY ul.endpoint, hour
			ORDER BY hour DESC`,
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}
		defer rows.Close()

		type row struct {
			Endpoint string    `json:"endpoint"`
			Requests int64     `json:"requests"`
			Tokens   int64     `json:"tokens"`
			Cost     float64   `json:"cost"`
			Hour     time.Time `json:"hour"`
		}
		var results []row
		totReq := int64(0)
		totTok := int64(0)
		totCost := 0.0

		for rows.Next() {
			var r row
			if err := rows.Scan(&r.Endpoint, &r.Requests, &r.Tokens, &r.Cost, &r.Hour); err != nil {
				continue
			}
			totReq += r.Requests
			totTok += r.Tokens
			totCost += r.Cost
			results = append(results, r)
		}

		c.JSON(http.StatusOK, gin.H{
			"total_requests": totReq,
			"total_tokens":   totTok,
			"total_cost":     totCost,
			"breakdown":      results,
		})
	}
}

// alertsHandler returns paginated alerts for the authenticated user.
func alertsHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 100 {
			limit = 20
		}
		offset := (page - 1) * limit

		ctx := context.Background()
		rows, err := pool.Query(ctx, `
			SELECT id, api_key_id, alert_type, message, resolved, created_at
			FROM alerts
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3`,
			userID, limit, offset,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}
		defer rows.Close()

		type alertRow struct {
			ID        string    `json:"id"`
			APIKeyID  *string   `json:"api_key_id"`
			AlertType string    `json:"alert_type"`
			Message   string    `json:"message"`
			Resolved  bool      `json:"resolved"`
			CreatedAt time.Time `json:"created_at"`
		}
		var alertList []alertRow
		for rows.Next() {
			var a alertRow
			if err := rows.Scan(&a.ID, &a.APIKeyID, &a.AlertType, &a.Message, &a.Resolved, &a.CreatedAt); err != nil {
				continue
			}
			alertList = append(alertList, a)
		}

		c.JSON(http.StatusOK, gin.H{
			"page":   page,
			"limit":  limit,
			"alerts": alertList,
		})
	}
}
