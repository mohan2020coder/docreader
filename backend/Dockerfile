FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /build/docreader ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata curl

RUN addgroup -S docreader && adduser -S docreader -G docreader

WORKDIR /app

COPY --from=builder /build/docreader .
COPY --from=builder /build/internal/database/migrations migrations/

RUN chown -R docreader:docreader /app

USER docreader

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

ENTRYPOINT ["./docreader"]
