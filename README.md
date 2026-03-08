<div align="center">

# ⚔ Sentinel

### Prevent $80k AI API disasters with one gateway.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev)
[![Next.js](https://img.shields.io/badge/Next.js-14-black?logo=next.js)](https://nextjs.org)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker)](https://docker.com)

**Open-source API Key Security Gateway for AI providers.**  
Monitor usage. Detect spikes. Kill the switch before your API bill explodes.

</div>

---

## The Problem

You give a developer an OpenAI API key.  
They ship it. Someone leaks it. A bot hammers it.  
You wake up to a $47,000 bill.

**Sentinel sits between your developers and AI providers, watching every request.**

---

## Architecture

```
Your Developer
     │
     ▼
┌─────────────────────────────────────┐
│          Sentinel Gateway           │  ← Go / Gin
│                                     │
│  ┌──────────┐  ┌─────────────────┐  │
│  │ JWT Auth │  │  Rate Limiter   │  │
│  └──────────┘  └─────────────────┘  │
│  ┌──────────┐  ┌─────────────────┐  │
│  │  Anomaly │  │  Kill Switch    │  │
│  │ Detector │  │  (auto-block)   │  │
│  └──────────┘  └─────────────────┘  │
└─────────────────────────────────────┘
     │
     ├── Redis   (counters, blocklists)
     ├── Postgres (keys, logs, alerts)
     │
     ▼
AI Provider (OpenAI / Anthropic / Gemini)
```

---

## Features

| Feature | Status |
|---|---|
| Proxy to OpenAI, Anthropic, Gemini, Generic | ✅ |
| JWT authentication | ✅ |
| AES-256-GCM API key encryption | ✅ |
| Per-key RPM / RPH / daily cost limits | ✅ |
| Anomaly detection (spike, cost, IP change) | ✅ |
| Auto kill switch (block IP + pause key) | ✅ |
| Email alerts (SMTP/Gmail) | ✅ |
| Webhook alerts | ✅ |
| Usage dashboard (Next.js 14) | ✅ |
| CLI (`sentinel init`) | ✅ |
| Docker Compose (one-line deploy) | ✅ |

---

## Quick Start

### 1. Install prerequisites

| Tool | Download |
|---|---|
| Go 1.22+ | https://go.dev/dl/ |
| Docker Desktop | https://www.docker.com/products/docker-desktop/ |

> Node.js is only needed for dashboard development. It's not required if you use Docker.

### 2. Clone & configure

```bash
git clone https://github.com/your-org/sentinel
cd sentinel
cp .env.example .env
```

Edit `.env` — the minimum required values:

```env
JWT_SECRET=your-super-secret-32-char-key-here
ENCRYPTION_KEY=<64-hex-chars>   # generate with: openssl rand -hex 32
POSTGRES_PASSWORD=yourpassword
REDIS_PASSWORD=yourpassword
```

Generate `ENCRYPTION_KEY`:
```bash
openssl rand -hex 32
```

### 3. Start everything

```bash
cd docker
docker compose up -d
```

- **Gateway:** http://localhost:8080
- **Dashboard:** http://localhost:3000

### 4. Register & add a key

```bash
# Register
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"strongpassword"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"strongpassword"}'
# → copy access_token

# Add your OpenAI key (it's encrypted at rest with AES-256)
curl -X POST http://localhost:8080/api-keys/add \
  -H 'Authorization: Bearer <ACCESS_TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{
    "label": "My OpenAI Key",
    "provider": "openai",
    "api_key": "sk-...",
    "rpm_limit": 60,
    "daily_cost_limit": 5.00
  }'
```

### 5. Proxy requests through Sentinel

Instead of calling OpenAI directly:
```
POST https://api.openai.com/v1/chat/completions
Authorization: Bearer sk-YOUR-OPENAI-KEY
```

Call Sentinel:
```
POST http://localhost:8080/proxy/openai/v1/chat/completions
Authorization: Bearer YOUR-SENTINEL-JWT-TOKEN
```

That's it. Sentinel validates your JWT, decrypts your key, tracks usage, runs anomaly detection, and forwards the request.

---

## API Reference

See [docs/API.md](docs/API.md) for the full endpoint reference.

---

## CLI

```bash
cd cli/sentinel-cli
go build -o sentinel .
./sentinel init
```

```
⚔  Sentinel Configuration
─────────────────────────
  AI provider (openai/anthropic/gemini/generic) [openai]: openai
  Gateway URL [http://localhost:8080]:
  Config file name [sentinel.config.json]:

✅  Config written to sentinel.config.json
```

---

## Anomaly Detection Rules

| Rule | Trigger |
|---|---|
| **RPM Spike** | Current RPM > rolling average × 5 |
| **Cost Spike** | >80% of daily budget consumed in <6 hours |
| **IP Country Change** | Request from different country than normal |

When any rule fires:
1. The offending IP is added to a Redis blocklist (24h)
2. The API key status is set to `paused` in Postgres
3. An alert is dispatched (email + webhook)
4. All subsequent requests from that key/IP return `403 Forbidden`

---

## Security

- Provider API keys: **AES-256-GCM encrypted** before being stored in Postgres
- Passwords: **bcrypt (cost 12)** hashed
- All protected routes require a **short-lived JWT** (15 min)
- Rate limits enforced via **Redis sliding window**
- No API keys ever logged in plaintext

---

## Development

```bash
# Gateway (Go)
cd gateway
go mod download
go run main.go

# Dashboard (Next.js)
cd dashboard
npm install
npm run dev
```

---

## Docker Services

| Service | Image | Port |
|---|---|---|
| gateway | Go multi-stage build | 8080 |
| dashboard | Next.js standalone | 3000 |
| postgres | postgres:16-alpine | 5432 |
| redis | redis:7-alpine | 6379 |

---

## License

MIT © Sentinel Contributors
