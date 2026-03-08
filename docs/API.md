# Sentinel API Reference

Base URL: `http://localhost:8080`

All protected endpoints require: `Authorization: Bearer <access_token>`

---

## Auth

### POST /auth/register

Register a new user.

**Request:**
```json
{ "email": "user@example.com", "password": "min8chars" }
```
**Response 201:**
```json
{ "id": "uuid", "email": "user@example.com" }
```

---

### POST /auth/login

**Request:**
```json
{ "email": "user@example.com", "password": "..." }
```
**Response 200:**
```json
{
  "access_token": "eyJ...",
  "refresh_token": "eyJ...",
  "expires_in": 900
}
```

---

## API Keys

### POST /api-keys/add

Add and encrypt a provider API key.

**Request:**
```json
{
  "label": "My OpenAI Key",
  "provider": "openai",
  "api_key": "sk-...",
  "rpm_limit": 60,
  "rph_limit": 1000,
  "daily_cost_limit": 10.00
}
```
Providers: `openai` | `anthropic` | `gemini` | `generic`

**Response 201:**
```json
{ "id": "uuid", "label": "...", "provider": "openai", "status": "active" }
```

---

### GET /api-keys

List all keys for the authenticated user. Keys are **never** returned in plaintext.

**Response 200:**
```json
{
  "keys": [
    {
      "id": "uuid",
      "label": "My OpenAI Key",
      "provider": "openai",
      "status": "active",
      "rpm_limit": 60,
      "rph_limit": 1000,
      "daily_cost_limit": 10,
      "created_at": "2026-01-01T00:00:00Z"
    }
  ]
}
```

---

### DELETE /api-keys/:id

Revoke a key permanently.

**Response 200:**
```json
{ "status": "revoked" }
```

---

## Proxy

### ANY /proxy/:provider/*path

Forward any HTTP method to the upstream AI provider.

- `:provider` — `openai` | `anthropic` | `gemini` | `generic`
- `*path` — the upstream path (e.g. `/v1/chat/completions`)

**Example:**
```
POST /proxy/openai/v1/chat/completions
Authorization: Bearer <JWT>
Content-Type: application/json

{ "model": "gpt-4o", "messages": [...] }
```

The gateway:
1. Validates JWT
2. Decrypts your stored provider key
3. Checks rate limits
4. Forwards to `https://api.openai.com/v1/chat/completions`
5. Parses token/cost from response
6. Runs anomaly detection
7. Returns the upstream response unchanged

**Error responses:**
| Code | Meaning |
|---|---|
| 400 | Unknown provider |
| 401 | Missing / invalid JWT |
| 403 | Key paused or IP blocked |
| 429 | Rate limit exceeded |
| 502 | Upstream unreachable |

---

## Usage Stats

### GET /usage

Aggregated usage stats for the last 24 hours.

**Response 200:**
```json
{
  "total_requests": 1240,
  "total_tokens": 482000,
  "total_cost": 0.964,
  "breakdown": [
    {
      "endpoint": "/proxy/:provider/*path",
      "requests": 100,
      "tokens": 40000,
      "cost": 0.08,
      "hour": "2026-01-01T14:00:00Z"
    }
  ]
}
```

---

## Alerts

### GET /alerts?page=1&limit=20

Paginated alerts for the authenticated user.

**Response 200:**
```json
{
  "page": 1,
  "limit": 20,
  "alerts": [
    {
      "id": "uuid",
      "api_key_id": "uuid",
      "alert_type": "anomaly_detected",
      "message": "rpm 320 exceeds 5× average (12)",
      "resolved": false,
      "created_at": "2026-01-01T15:00:00Z"
    }
  ]
}
```

Alert types: `anomaly_detected` | `cost_spike` | `rate_limit_exceeded` | `ip_blocked` | `key_paused`
