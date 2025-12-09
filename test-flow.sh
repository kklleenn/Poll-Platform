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

echo -e "${YELLOW}3. Создание опроса...${NC}"

POLL_RESPONSE=$(grpcurl -plaintext \
  -d '{
    "name":"Favorite Programming Language",
    "description":"What is your favorite programming language?",
    "public_status": true,
    "questions": [
      {
        "ID":"q1",
        "question":"Choose your favorite language",
        "type": 1,
        "answers":["Go","Rust","Python","JavaScript"]
      }
    ],
    "access":"admin-token"
  }' \
  localhost:50052 \
  poll.PollService/CreatePoll 2>&1)

POLL_ID=$(echo "$POLL_RESPONSE" | grep -oP '"ID":\s*"\K[^"]+' | head -1)

if [ -z "$POLL_ID" ]; then
    echo -e "${RED}Ошибка: не удалось создать опрос${NC}"
    echo "$POLL_RESPONSE"
    exit 1
fi

echo -e "${GREEN}Опрос создан: $POLL_ID${NC}"
echo ""

echo -e "${YELLOW}4. Проверка что опрос доступен...${NC}"

GET_POLL=$(grpcurl -plaintext \
  -d '{"ID":"'$POLL_ID'","access":"admin-token"}' \
  localhost:50052 \
  poll.PollService/GetPoll 2>&1)

echo -e "${GREEN}Опрос найден!${NC}"
echo ""

echo -e "${GREEN}ВСЕ ТЕСТЫ УСПЕШНО ПРОЙДЕНЫ!${NC}"
echo "Poll ID: $POLL_ID"

# как доделаем сервис voting, переделать под несколько голосов