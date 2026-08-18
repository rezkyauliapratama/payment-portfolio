# Multi-stage build for payment-gateway
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY libs/ ./libs/

COPY services/payment-gateway/go.mod services/payment-gateway/go.sum ./services/payment-gateway/

WORKDIR /app/services/payment-gateway

RUN go mod download

COPY services/payment-gateway/ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/server \
    ./cmd/api

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Jakarta

RUN addgroup -g 1000 appgroup && \
    adduser -u 1000 -G appgroup -s /bin/sh -D appuser

WORKDIR /app

COPY --from=builder /app/bin/server /app/server
RUN chown -R appuser:appgroup /app

USER appuser
EXPOSE 8093

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8093/health || exit 1

CMD ["/app/server"]
