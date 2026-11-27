# ── Build Stage ───────────────────────────────────
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Download dependencies first (cached layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /server \
    ./cmd/server

# ── Run Stage ─────────────────────────────────────
FROM alpine:3.19

# ghostscript compresses uploaded PDFs (internal/service/filecompress).
RUN apk add --no-cache ca-certificates wget ghostscript

# Non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /server /server
COPY --from=builder /app/db/migrations /migrations

RUN mkdir -p /data/uploads && chown appuser:appgroup /data/uploads

USER appuser

EXPOSE 8080

ENTRYPOINT ["/server"]
