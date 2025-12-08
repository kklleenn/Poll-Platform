FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/poll-service ./services/poll/cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/bin/poll-service .
COPY /.env /app/config/.env

RUN adduser -D -g '' appuser
USER appuser

EXPOSE 50052 8080

CMD ["./poll-service"]
