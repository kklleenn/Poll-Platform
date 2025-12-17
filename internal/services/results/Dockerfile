FROM golang:1.24-alpine as builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -a -installsuffix cgo -o results-service ./internal/services/results/cmd
FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata curl

RUN curl -fL -o /tmp/grpcurl.tar.gz https://github.com/fullstorydev/grpcurl/releases/download/v1.8.9/grpcurl_1.8.9_linux_x86_64.tar.gz && \
    tar -xzf /tmp/grpcurl.tar.gz -C /usr/local/bin/ && \
    rm /tmp/grpcurl.tar.gz && \
    chmod +x /usr/local/bin/grpcurl
WORKDIR /app
COPY --from=builder /build/results-service .
EXPOSE 50054
CMD ["./results-service"]
