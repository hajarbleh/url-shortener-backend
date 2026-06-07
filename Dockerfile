# ── Stage 1: build ──────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

# Install build tools needed for some CGO-adjacent packages
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Cache dependency downloads separately from source compilation
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a fully-static binary; CGO not needed (pure-Go drivers)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server ./main.go

# ── Stage 2: run ─────────────────────────────────────────────────────────────
FROM alpine:3.21

# ca-certificates for outbound HTTPS; tzdata for proper time handling
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080

ENTRYPOINT ["./server"]
