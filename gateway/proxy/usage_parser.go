package proxy

import (
	"encoding/json"
	"log"
)

// usageResponse is the generic structure shared across providers.
type usageResponse struct {
	Usage struct {
		// OpenAI fields
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
		// Anthropic fields
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	// Gemini wraps usage differently.
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

// Cost per 1k tokens in USD (rough MVP estimates – update per model pricing).
var costPer1kTokens = map[string]float64{
	"openai":    0.002,  // gpt-3.5-turbo average
	"anthropic": 0.008,  // claude-3 average
	"gemini":    0.0005, // gemini-1.5-flash
	"generic":   0.002,
}

// parseUsage extracts token count and estimated cost from the provider's response body.
func parseUsage(provider string, body []byte) (int64, float64) {
	var resp usageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		log.Printf("usage parse error for %s: %v", provider, err)
		return 0, 0
	}

	var tokens int64
	switch provider {
	case "anthropic":
		tokens = int64(resp.Usage.InputTokens + resp.Usage.OutputTokens)
	case "gemini":
		tokens = int64(resp.UsageMetadata.TotalTokenCount)
	default: // openai + generic
		tokens = int64(resp.Usage.TotalTokens)
	}

	rate := costPer1kTokens[provider]
	cost := float64(tokens) / 1000.0 * rate

	return tokens, cost
}
