FROM golang:1.24-alpine as builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -a -installsuffix cgo -o analytics-service ./internal/services/analytics/cmd/app_analytics/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /build/analytics-service .

EXPOSE 50055

CMD ["./analytics-service"]
