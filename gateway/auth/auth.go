package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sentinel/gateway/config"
	"github.com/sentinel/gateway/cryptoutil"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// ── Register ──────────────────────────────────────────────────────────────────

type registerRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// Register handles POST /auth/register.
func Register(cfg *config.Config, pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req registerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "hash_failed"})
			return
		}

		ctx := context.Background()
		var userID string
		err = pool.QueryRow(ctx,
			"INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
			req.Email, string(hash),
		).Scan(&userID)
		if err != nil {
			// Duplicate email will trigger a unique constraint violation.
			c.JSON(http.StatusConflict, gin.H{"error": "email_already_registered"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": userID, "email": req.Email})
	}
}

// ── Login ─────────────────────────────────────────────────────────────────────

type loginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login handles POST /auth/login.
func Login(cfg *config.Config, pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		var userID, passwordHash string
		err := pool.QueryRow(ctx,
			"SELECT id, password_hash FROM users WHERE email = $1", req.Email,
		).Scan(&userID, &passwordHash)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
			return
		}

		accessToken, err := generateToken(cfg, userID, time.Duration(cfg.JWTAccessExpiryMin)*time.Minute)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token_generation_failed"})
			return
		}
		refreshToken, err := generateToken(cfg, userID, time.Duration(cfg.JWTRefreshExpiryDay)*24*time.Hour)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token_generation_failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"expires_in":    cfg.JWTAccessExpiryMin * 60,
		})
	}
}

// ── JWT Middleware ─────────────────────────────────────────────────────────────

// JWTMiddleware validates Bearer tokens and sets user_id in the Gin context.
func JWTMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing_token"})
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWTSecret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid_token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid_claims"})
			return
		}

		c.Set("user_id", claims["sub"])
		c.Next()
	}
}

// ── API Key Management ────────────────────────────────────────────────────────

type addKeyRequest struct {
	Label    string  `json:"label"    binding:"required"`
	Provider string  `json:"provider" binding:"required,oneof=openai anthropic gemini generic"`
	APIKey   string  `json:"api_key"  binding:"required"`
	RPMLimit int64   `json:"rpm_limit"`
	RPHLimit int64   `json:"rph_limit"`
	DailyCost float64 `json:"daily_cost_limit"`
}

// AddAPIKey handles POST /api-keys/add.
func AddAPIKey(cfg *config.Config, pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req addKeyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userID := c.GetString("user_id")

		encrypted, err := cryptoutil.Encrypt(cfg.EncryptionKey, req.APIKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption_failed"})
			return
		}

		rpmLimit := req.RPMLimit
		if rpmLimit <= 0 {
			rpmLimit = cfg.DefaultRPM
		}
		rphLimit := req.RPHLimit
		if rphLimit <= 0 {
			rphLimit = cfg.DefaultRPH
		}
		dailyCost := req.DailyCost
		if dailyCost <= 0 {
			dailyCost = cfg.DefaultDailyCost
		}

		ctx := context.Background()
		var keyID string
		err = pool.QueryRow(ctx, `
			INSERT INTO api_keys (user_id, label, provider, api_key_encrypted, rpm_limit, rph_limit, daily_cost_limit)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id`,
			userID, req.Label, req.Provider, encrypted, rpmLimit, rphLimit, dailyCost,
		).Scan(&keyID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"id":       keyID,
			"label":    req.Label,
			"provider": req.Provider,
			"status":   "active",
		})
	}
}

// ListAPIKeys handles GET /api-keys.
func ListAPIKeys(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		ctx := context.Background()

		rows, err := pool.Query(ctx, `
			SELECT id, label, provider, status, rpm_limit, rph_limit, daily_cost_limit, created_at
			FROM api_keys
			WHERE user_id = $1
			ORDER BY created_at DESC`,
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}
		defer rows.Close()

		type keyRow struct {
			ID            string    `json:"id"`
			Label         string    `json:"label"`
			Provider      string    `json:"provider"`
			Status        string    `json:"status"`
			RPMLimit      int64     `json:"rpm_limit"`
			RPHLimit      int64     `json:"rph_limit"`
			DailyCostLimit float64  `json:"daily_cost_limit"`
			CreatedAt     time.Time `json:"created_at"`
		}
		var keys []keyRow
		for rows.Next() {
			var k keyRow
			if err := rows.Scan(&k.ID, &k.Label, &k.Provider, &k.Status,
				&k.RPMLimit, &k.RPHLimit, &k.DailyCostLimit, &k.CreatedAt); err != nil {
				continue
			}
			keys = append(keys, k)
		}

		c.JSON(http.StatusOK, gin.H{"keys": keys})
	}
}

// RevokeAPIKey handles DELETE /api-keys/:id.
func RevokeAPIKey(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		keyID := c.Param("id")
		ctx := context.Background()

		tag, err := pool.Exec(ctx,
			"UPDATE api_keys SET status = 'revoked' WHERE id = $1 AND user_id = $2",
			keyID, userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}
		if tag.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "key_not_found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "revoked"})
	}
}

// ── Helper ────────────────────────────────────────────────────────────────────

func generateToken(cfg *config.Config, userID string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(expiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}
