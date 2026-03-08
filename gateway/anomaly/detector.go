package anomaly

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sentinel/gateway/config"
)

// AnomalyEvent is emitted when a rule is triggered.
type AnomalyEvent struct {
	APIKeyID  string
	UserID    string
	IP        string
	Rule      string
	Detail    string
	Timestamp time.Time
}

// Detector runs rule-based anomaly checks after each proxied request.
type Detector struct {
	cfg  *config.Config
	pool *pgxpool.Pool
	rdb  *redis.Client
}

// NewDetector creates a ready Detector.
func NewDetector(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) *Detector {
	return &Detector{cfg: cfg, pool: pool, rdb: rdb}
}

// Check runs all anomaly rules for the given key/IP.
// Returns a non-nil AnomalyEvent if any rule fires, nil otherwise.
func (d *Detector) Check(ctx context.Context, apiKeyID, userID, ip string) *AnomalyEvent {
	if evt := d.checkRPMSpike(ctx, apiKeyID, userID, ip); evt != nil {
		return evt
	}
	if evt := d.checkCostSpike(ctx, apiKeyID, userID, ip); evt != nil {
		return evt
	}
	if evt := d.checkIPCountryChange(ctx, apiKeyID, userID, ip); evt != nil {
		return evt
	}
	return nil
}

// ── Rule 1: RPM spike ─────────────────────────────────────────────────────────
// Fires if current RPM > rolling average RPM × 5.
func (d *Detector) checkRPMSpike(ctx context.Context, apiKeyID, userID, ip string) *AnomalyEvent {
	rpmKey := fmt.Sprintf("rpm:%s", apiKeyID)
	rpmVal, err := d.rdb.Get(ctx, rpmKey).Result()
	if err != nil {
		return nil
	}
	rpm, _ := strconv.ParseFloat(rpmVal, 64)

	avgKey := fmt.Sprintf("avg_rpm:%s", apiKeyID)
	avgVal, _ := d.rdb.Get(ctx, avgKey).Result()
	avg, _ := strconv.ParseFloat(avgVal, 64)

	// Update rolling average (exponential moving average, α = 0.1).
	newAvg := avg
	if avg == 0 {
		newAvg = rpm
	} else {
		newAvg = avg*0.9 + rpm*0.1
	}
	d.rdb.Set(ctx, avgKey, fmt.Sprintf("%.4f", newAvg), 7*24*time.Hour)

	// Never trigger on the very first requests.
	if avg < 5 {
		return nil
	}
	if rpm > avg*5 {
		return &AnomalyEvent{
			APIKeyID:  apiKeyID,
			UserID:    userID,
			IP:        ip,
			Rule:      "rpm_spike",
			Detail:    fmt.Sprintf("rpm %.0f exceeds 5× average (%.0f)", rpm, avg),
			Timestamp: time.Now(),
		}
	}
	return nil
}

// ── Rule 2: Hourly cost spike ─────────────────────────────────────────────────
// Fires if hourly cost > per-key daily limit (used as a per-hour proxy).
func (d *Detector) checkCostSpike(ctx context.Context, apiKeyID, userID, ip string) *AnomalyEvent {
	costKey := fmt.Sprintf("daily_cost:%s", apiKeyID)
	costVal, err := d.rdb.Get(ctx, costKey).Result()
	if err != nil {
		return nil
	}
	cost, _ := strconv.ParseFloat(costVal, 64)

	// Fetch per-key daily limit from DB.
	var limit float64
	_ = d.pool.QueryRow(ctx,
		"SELECT daily_cost_limit FROM api_keys WHERE id = $1", apiKeyID).Scan(&limit)
	if limit == 0 {
		limit = d.cfg.DefaultDailyCost
	}

	// Spike = consumed > 80% of daily budget within first 6 hours.
	var firstSeen time.Time
	_ = d.pool.QueryRow(ctx,
		"SELECT MIN(timestamp) FROM usage_logs WHERE api_key_id = $1 AND timestamp > NOW() - INTERVAL '24 hours'",
		apiKeyID).Scan(&firstSeen)
	age := time.Since(firstSeen)

	if age < 6*time.Hour && cost > limit*0.8 {
		return &AnomalyEvent{
			APIKeyID:  apiKeyID,
			UserID:    userID,
			IP:        ip,
			Rule:      "cost_spike",
			Detail:    fmt.Sprintf("$%.4f cost in %.1f hours (limit $%.2f/day)", cost, age.Hours(), limit),
			Timestamp: time.Now(),
		}
	}
	return nil
}

// ── Rule 3: IP country change ─────────────────────────────────────────────────
// Fires if the request country differs from the key's normal country.
func (d *Detector) checkIPCountryChange(ctx context.Context, apiKeyID, userID, ip string) *AnomalyEvent {
	country, err := d.lookupCountry(ctx, ip)
	if err != nil || country == "" {
		return nil
	}

	normalKey := fmt.Sprintf("normal_country:%s", apiKeyID)
	normalCountry, _ := d.rdb.Get(ctx, normalKey).Result()

	if normalCountry == "" {
		// First request — record as normal.
		d.rdb.Set(ctx, normalKey, country, 30*24*time.Hour)
		return nil
	}

	if country != normalCountry {
		return &AnomalyEvent{
			APIKeyID:  apiKeyID,
			UserID:    userID,
			IP:        ip,
			Rule:      "ip_country_change",
			Detail:    fmt.Sprintf("request from %s, normal country is %s", country, normalCountry),
			Timestamp: time.Now(),
		}
	}
	return nil
}

// lookupCountry queries ipapi.co (free, no key required) with a 1hr Redis cache.
func (d *Detector) lookupCountry(ctx context.Context, ip string) (string, error) {
	cacheKey := fmt.Sprintf("geo:%s", ip)
	if cached, err := d.rdb.Get(ctx, cacheKey).Result(); err == nil {
		return cached, nil
	}

	url := fmt.Sprintf("https://ipapi.co/%s/country/", ip)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "sentinel-gateway/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var country string
	if err := json.NewDecoder(resp.Body).Decode(&country); err != nil {
		// ipapi.co may return plain text; try reading directly.
		log.Printf("geo decode: %v", err)
		return "", nil
	}

	d.rdb.Set(ctx, cacheKey, country, time.Hour)
	return country, nil
}
