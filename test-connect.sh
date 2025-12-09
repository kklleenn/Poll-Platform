#!/bin/bash

set -e

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}POLL PLATFORM - INTEGRATION TEST${NC}"
echo ""

echo -e "${YELLOW}1. Проверка что сервисы запущены...${NC}"
if ! docker-compose ps | grep -q "Up"; then
    echo -e "${RED}Docker Compose сервисы не запущены!${NC}"
    exit 1
fi
echo -e "${GREEN}Все сервисы запущены${NC}"
echo ""

echo -e "${YELLOW}2. Проверка подключения к сервисам...${NC}"


for port in 50051 50052 50053 50054; do
    if timeout 2 bash -c "</dev/tcp/localhost/$port" 2>/dev/null; then
        echo -e "${GREEN}Service on port $port - OK${NC}"
    else
        echo -e "${RED}Service on port $port - FAILED${NC}"
        exit 1
    fi
done
echo ""

echo -e "${YELLOW}3. Проверка gRPC методов...${NC}"


echo "Poll Service methods:"
grpcurl -plaintext localhost:50052 list 2>/dev/null | head -5

echo ""
echo "Voting Service methods:"
grpcurl -plaintext localhost:50053 list 2>/dev/null | head -5

echo ""
echo "Results Service methods:"
grpcurl -plaintext localhost:50054 list 2>/dev/null | head -5

echo ""
echo -e "${GREEN}ВСЕ СЕРВИСЫ ГОТОВЫ К ИСПОЛЬЗОВАНИЮ!${NC}"
echo ""
echo -e "${YELLOW}Доступные сервисы:${NC}"
echo "├─ Auth Service: localhost:50051 (HTTP: 8080)"
echo "├─ Poll Service: localhost:50052 (HTTP: 8081)"
echo "├─ Voting Service: localhost:50053 (HTTP: 8082)"
echo "└─ Results Service: localhost:50054 (HTTP: 8083)"
echo ""
echo -e "${YELLOW}Для отладки используй:${NC}"
echo "grpcurl -plaintext localhost:50052 describe poll.PollService"
echo "grpcurl -plaintext localhost:50052 list poll"
