package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type webhookPayload struct {
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}

// SendWebhook POSTs a JSON alert payload to the configured webhook URL.
func SendWebhook(url, alertType, message string) error {
	if url == "" {
		return nil
	}

	payload := webhookPayload{
		Type:      alertType,
		Message:   message,
		Timestamp: time.Now().UTC(),
		Source:    "sentinel-gateway",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}
