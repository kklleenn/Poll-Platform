FROM golang:1.24-alpine as builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -a -installsuffix cgo -o auth-service ./internal/services/auth/cmd/app
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/auth-service .
EXPOSE 50051
CMD ["./auth-service"]
