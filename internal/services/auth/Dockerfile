FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /app

COPY go.mod go.sum* ./
COPY services/auth-service/go.mod services/auth-service/go.sum* ./services/auth-service/

WORKDIR /app/services/auth-service
RUN go mod download

WORKDIR /app
COPY . .

WORKDIR /app/services/auth-service
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/auth-service \
    ./cmd/app/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/bin/auth-service /app/auth-service

COPY --from=builder /app/services/auth-service/migrations /app/migrations

RUN chown -R appuser:appuser /app

USER appuser

EXPOSE 50051

ENTRYPOINT ["/app/auth-service"]
