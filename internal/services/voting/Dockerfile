FROM golang:1.24-alpine as builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -a -installsuffix cgo -o voting-service ./internal/services/voting/cmd
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/voting-service .
EXPOSE 50053
CMD ["./voting-service"]
