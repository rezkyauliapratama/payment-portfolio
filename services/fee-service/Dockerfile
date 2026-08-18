# Multi-stage build for fee-service
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY libs/ ./libs/

COPY services/fee-service/go.mod services/fee-service/go.sum ./services/fee-service/

WORKDIR /app/services/fee-service

RUN go mod download

COPY services/fee-service/ .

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
EXPOSE 8092

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8092/health || exit 1

CMD ["/app/server"]
