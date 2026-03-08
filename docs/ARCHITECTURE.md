# Sentinel — Architecture

## Overview

Sentinel is a reverse proxy that sits between developers and AI API providers. Every request passes through the gateway, which handles authentication, rate limiting, anomaly detection, and logging — all without the upstream provider being aware.

```
┌─────────────┐      ┌──────────────────────────────────────────┐      ┌─────────────────┐
│  Developer  │─────▶│            Sentinel Gateway              │─────▶│  AI Provider    │
│  (any SDK)  │      │         (Go / Gin — port 8080)           │      │  OpenAI et al.  │
└─────────────┘      └──────────────────────────────────────────┘      └─────────────────┘
                                        │
                            ┌───────────┴───────────┐
                            ▼                       ▼
                     ┌────────────┐         ┌─────────────┐
                     │ PostgreSQL │         │    Redis    │
                     │  (port 5432)│         │ (port 6379) │
                     └────────────┘         └─────────────┘
```

## Request Lifecycle

```
1. Request arrives at /proxy/:provider/*path
        │
        ▼
2. JWTMiddleware — validates Bearer token, extracts user_id
        │
        ▼
3. Security middleware — checks IP blocklist (Redis) + key status (Postgres)
        │
        ▼
4. validateKeyMiddleware — loads active key from DB, decrypts with AES-256-GCM
        │
        ▼
5. RateLimiter — checks RPM / RPH / daily_cost counters in Redis → 429 if exceeded
        │
        ▼
6. proxyHandler — builds upstream HTTP request, fires it, reads response body
        │
        ├──▶ (goroutine) AnomalyDetector.Check()
        │         ├── RPM spike rule
        │         ├── Cost spike rule
        │         └── IP country change rule
        │              └── if triggered → BlockIP() + PauseKey() + Dispatcher.DispatchAnomaly()
        │
        ▼
7. UsageTracker middleware (post-handler)
        ├── Redis INCR counters (rpm, rph, daily_cost)
        └── (goroutine) INSERT INTO usage_logs
```

## Module Map

```
sentinel/
├── gateway/
│   ├── main.go              — entrypoint, Gin server, graceful shutdown
│   ├── config/config.go     — env-based config struct
│   ├── auth/auth.go         — register, login, JWT middleware, key CRUD
│   ├── cryptoutil/crypto.go — AES-256-GCM encrypt/decrypt
│   ├── proxy/
│   │   ├── handler.go       — route registration, proxy logic
│   │   ├── usage_parser.go  — token/cost extraction per provider
│   │   └── stats.go         — GET /usage and GET /alerts handlers
│   ├── middleware/
│   │   ├── logger.go        — request logging
│   │   ├── usage.go         — async usage tracking (Redis + Postgres)
│   │   ├── rate_limit.go    — sliding window rate limiter
│   │   └── security.go      — IP blocklist + key status guard + kill switch helpers
│   ├── anomaly/detector.go  — rule-based anomaly detection engine
│   └── alerts/
│       ├── dispatcher.go    — fan-out alert sending + DB persistence
│       ├── email.go         — SMTP email sender
│       └── webhook.go       — HTTP POST webhook sender
│
├── dashboard/               — Next.js 14, Tailwind, Recharts
│   ├── app/
│   │   ├── layout.tsx       — sidebar shell
│   │   ├── page.tsx         — Overview (stats + chart)
│   │   ├── alerts/page.tsx  — Alert list
│   │   └── api-keys/page.tsx — Key management (add/revoke)
│   ├── components/
│   │   ├── StatCard.tsx
│   │   ├── UsageChart.tsx   — Recharts line chart
│   │   └── AlertBadge.tsx
│   └── services/gateway.ts  — typed fetch wrappers for gateway API
│
├── cli/sentinel-cli/main.go — Cobra CLI: sentinel init
├── database/migrations/     — golang-migrate SQL files
└── docker/docker-compose.yml
```

## Security Design

| Concern | Implementation |
|---|---|
| Provider API key storage | AES-256-GCM, master key from env var, base64 encoded |
| Password storage | bcrypt cost 12 |
| Session tokens | HMAC-SHA256 JWT, 15min access + 7d refresh |
| Rate limiting | Redis sliding window (no race conditions) |
| IP blocking | Redis key with 24hr TTL |
| Key suspension | Postgres `status` field; checked at every proxy request |
| Injection | Parameterised SQL queries only (`pgx` named placeholders) |
| SSRF protection | Provider URLs are whitelisted in config; custom URLs only via `generic` with explicit admin config |

## Scalability Notes

- The gateway is stateless — scale horizontally behind any load balancer.
- Redis is the coordination layer for all rate limit state.
- Postgres writes are fire-and-forget goroutines to keep proxy latency minimal.
- Target: **1,000 req/sec with <50ms p99 latency** on a single Go instance.
