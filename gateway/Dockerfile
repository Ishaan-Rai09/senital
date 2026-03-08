# ─── Stage 1: Build ───────────────────────────────────────────────────────────
# Build context = sentinel/ root (set in docker-compose.yml)
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy gateway source
COPY gateway/ .

# go mod tidy downloads all deps and generates go.sum from scratch
RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o sentinel-gateway ./main.go

# Copy database migrations so the gateway binary can run them at startup
COPY database/migrations/ /database/migrations/

# ─── Stage 2: Runtime ─────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /

COPY --from=builder /app/sentinel-gateway /sentinel-gateway
COPY --from=builder /database/migrations /database/migrations

EXPOSE 8080

ENTRYPOINT ["/sentinel-gateway"]
