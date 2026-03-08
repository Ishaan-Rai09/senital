package proxy

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sentinel/gateway/alerts"
	"github.com/sentinel/gateway/anomaly"
	"github.com/sentinel/gateway/auth"
	"github.com/sentinel/gateway/config"
	"github.com/sentinel/gateway/cryptoutil"
	"github.com/sentinel/gateway/middleware"
)

// RegisterRoutes mounts all gateway route groups on the Gin engine.
func RegisterRoutes(
	r *gin.Engine,
	cfg *config.Config,
	pool *pgxpool.Pool,
	rdb *redis.Client,
	dispatcher *alerts.Dispatcher,
) {
	detector := anomaly.NewDetector(cfg, pool, rdb)

	// ── Public auth routes ────────────────────────────────────────────────────
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", auth.Register(cfg, pool))
		authGroup.POST("/login", auth.Login(cfg, pool))
	}

	// ── Protected routes (JWT required) ───────────────────────────────────────
	protected := r.Group("/")
	protected.Use(auth.JWTMiddleware(cfg))
	protected.Use(middleware.Security(pool, rdb))
	{
		// API key management
		protected.POST("/api-keys/add", auth.AddAPIKey(cfg, pool))
		protected.GET("/api-keys", auth.ListAPIKeys(pool))
		protected.DELETE("/api-keys/:id", auth.RevokeAPIKey(pool))

		// Usage & alerts
		protected.GET("/usage", usageHandler(pool, rdb))
		protected.GET("/alerts", alertsHandler(pool))

		// Proxy
		proxyGroup := protected.Group("/proxy")
		proxyGroup.Use(validateKeyMiddleware(cfg, pool, rdb))
		proxyGroup.Use(middleware.RateLimiter(cfg, pool, rdb))
		proxyGroup.Any("/:provider/*path", proxyHandler(cfg, pool, rdb, detector, dispatcher))
		proxyGroup.Use(middleware.UsageTracker(cfg, pool, rdb))
	}
}

// validateKeyMiddleware loads the API key record from DB and sets it in context.
func validateKeyMiddleware(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		provider := c.Param("provider")
		userID := c.GetString("user_id")

		ctx := context.Background()
		var (
			keyID           string
			encryptedKey    string
			status          string
			rpmLimit        int64
			rphLimit        int64
			dailyCostLimit  float64
		)
		err := pool.QueryRow(ctx, `
			SELECT id, api_key_encrypted, status, rpm_limit, rph_limit, daily_cost_limit
			FROM api_keys
			WHERE user_id = $1 AND provider = $2 AND status = 'active'
			ORDER BY created_at DESC LIMIT 1`,
			userID, provider,
		).Scan(&keyID, &encryptedKey, &status, &rpmLimit, &rphLimit, &dailyCostLimit)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":  "no_active_key",
				"detail": fmt.Sprintf("no active %s API key found for your account", provider),
			})
			return
		}

		plainKey, err := cryptoutil.Decrypt(cfg.EncryptionKey, encryptedKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "key_decryption_failed",
			})
			return
		}

		c.Set("api_key_id", keyID)
		c.Set("provider_key", plainKey)
		c.Set("limit_rpm", rpmLimit)
		c.Set("limit_rph", rphLimit)
		c.Set("limit_daily_cost", dailyCostLimit)
		c.Next()
	}
}

// proxyHandler forwards the request to the upstream provider.
func proxyHandler(
	cfg *config.Config,
	pool *pgxpool.Pool,
	rdb *redis.Client,
	detector *anomaly.Detector,
	dispatcher *alerts.Dispatcher,
) gin.HandlerFunc {
	client := &http.Client{Timeout: 120 * time.Second}

	return func(c *gin.Context) {
		provider := c.Param("provider")
		urlPath := c.Param("path")
		userID := c.GetString("user_id")
		apiKeyID := c.GetString("api_key_id")
		providerKey := c.GetString("provider_key")

		baseURL, ok := cfg.Providers[provider]
		if !ok || baseURL == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error":  "unknown_provider",
				"detail": fmt.Sprintf("provider %q is not configured", provider),
			})
			return
		}

		upstreamURL := strings.TrimRight(baseURL, "/") + urlPath
		if c.Request.URL.RawQuery != "" {
			upstreamURL += "?" + c.Request.URL.RawQuery
		}

		// Build upstream request — copy method, body, and safe headers.
		upReq, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, upstreamURL, c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{"error": "upstream_request_failed"})
			return
		}
		copyHeaders(c.Request.Header, upReq.Header, provider)
		setProviderAuth(upReq, provider, providerKey)

		resp, err := client.Do(upReq)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error":  "upstream_unreachable",
				"detail": err.Error(),
			})
			return
		}
		defer resp.Body.Close()

		// Read body to parse usage metrics, then forward.
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{"error": "upstream_read_failed"})
			return
		}

		tokens, cost := parseUsage(provider, respBody)
		c.Set("usage_tokens", tokens)
		c.Set("usage_cost", cost)

		// Copy response headers and status.
		for k, vals := range resp.Header {
			for _, v := range vals {
				c.Header(k, v)
			}
		}
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)

		// ── Anomaly detection (async) ─────────────────────────────────────────
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if evt := detector.Check(ctx, apiKeyID, userID, c.ClientIP()); evt != nil {
				log.Printf("anomaly detected: %s – %s", evt.Rule, evt.Detail)
				// Kill switch
				if err := middleware.BlockIP(rdb, c.ClientIP()); err != nil {
					log.Printf("block IP error: %v", err)
				}
				if err := middleware.PauseKey(pool, apiKeyID); err != nil {
					log.Printf("pause key error: %v", err)
				}
				dispatcher.DispatchAnomaly(userID, evt)
			}
		}()
	}
}

// copyHeaders copies safe request headers to the upstream request.
func copyHeaders(src, dst http.Header, provider string) {
	allowedHeaders := map[string]bool{
		"Content-Type":    true,
		"Accept":          true,
		"Accept-Encoding": true,
		"User-Agent":      true,
		// Anthropic-specific
		"Anthropic-Version": true,
		"X-Api-Version":     true,
	}
	for k, vals := range src {
		if allowedHeaders[k] {
			for _, v := range vals {
				dst.Add(k, v)
			}
		}
	}
}

// setProviderAuth adds the provider-specific Authorization header.
func setProviderAuth(req *http.Request, provider, key string) {
	switch provider {
	case "anthropic":
		req.Header.Set("x-api-key", key)
		if req.Header.Get("Anthropic-Version") == "" {
			req.Header.Set("Anthropic-Version", "2023-06-01")
		}
	case "gemini":
		// Gemini uses query param for API key.
		q := req.URL.Query()
		q.Set("key", key)
		req.URL.RawQuery = q.Encode()
	default: // openai + generic
		req.Header.Set("Authorization", "Bearer "+key)
	}
}
