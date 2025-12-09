FROM golang:1.24-alpine as builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -a -installsuffix cgo -o poll-service ./internal/services/poll/cmd
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/poll-service .
EXPOSE 50052
CMD ["./poll-service"]
