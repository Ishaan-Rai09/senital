package alerts

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sentinel/gateway/anomaly"
	"github.com/sentinel/gateway/config"
)

// AlertType matches the Postgres alert_type enum.
type AlertType string

const (
	AnomalyDetected   AlertType = "anomaly_detected"
	CostSpike         AlertType = "cost_spike"
	RateLimitExceeded AlertType = "rate_limit_exceeded"
	IPBlocked         AlertType = "ip_blocked"
	KeyPaused         AlertType = "key_paused"
)

// Dispatcher fans out alerts to all enabled channels and writes them to the DB.
type Dispatcher struct {
	cfg  *config.Config
	pool *pgxpool.Pool
}

// NewDispatcher creates a Dispatcher.
func NewDispatcher(cfg *config.Config, pool *pgxpool.Pool) *Dispatcher {
	return &Dispatcher{cfg: cfg, pool: pool}
}

// Dispatch sends an alert to all channels (email, webhook) and persists to DB.
// It is safe to call from a goroutine.
func (d *Dispatcher) Dispatch(userID, apiKeyID string, t AlertType, message string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// ── Persist to database ────────────────────────────────────────────────
		if err := d.persist(ctx, userID, apiKeyID, t, message); err != nil {
			log.Printf("alert persist error: %v", err)
		}

		// ── Email ──────────────────────────────────────────────────────────────
		if d.cfg.SMTPUsername != "" {
			if err := SendEmail(d.cfg, "[Sentinel] "+string(t), message); err != nil {
				log.Printf("alert email error: %v", err)
			}
		}

		// ── Webhook ────────────────────────────────────────────────────────────
		if d.cfg.WebhookURL != "" {
			if err := SendWebhook(d.cfg.WebhookURL, string(t), message); err != nil {
				log.Printf("alert webhook error: %v", err)
			}
		}
	}()
}

// DispatchAnomaly is a convenience wrapper for AnomalyEvents.
func (d *Dispatcher) DispatchAnomaly(userID string, evt *anomaly.AnomalyEvent) {
	t := AnomalyDetected
	if evt.Rule == "cost_spike" {
		t = CostSpike
	}
	msg := evt.Detail
	d.Dispatch(userID, evt.APIKeyID, t, msg)
}

func (d *Dispatcher) persist(ctx context.Context, userID, apiKeyID string, t AlertType, message string) error {
	_, err := d.pool.Exec(ctx, `
		INSERT INTO alerts (user_id, api_key_id, alert_type, message)
		VALUES ($1, NULLIF($2,''), $3::alert_type, $4)`,
		userID, apiKeyID, string(t), message,
	)
	return err
}
