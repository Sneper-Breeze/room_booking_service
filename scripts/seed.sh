#!/bin/bash
# Seed script - создание тестовых данных для нагрузочного тестирования

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "=== Room Booking Service - Test Data Seeder ==="

# Получить admin токен
echo "Getting admin token..."
TOKEN=$(curl -s -X POST "$BASE_URL/dummyLogin" \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}' | jq -r '.token')

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
    echo "Error: Failed to get token"
    exit 1
fi

echo "Creating test room..."
ROOM_RESP=$(curl -s -X POST "$BASE_URL/rooms/create" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Load Test Room", "capacity": 10}')

ROOM_ID=$(echo $ROOM_RESP | jq -r '.room.id')

if [ -z "$ROOM_ID" ] || [ "$ROOM_ID" = "null" ]; then
    echo "Error: Failed to create room"
    exit 1
fi

echo "Creating schedule (Mon-Fri, 09:00-18:00)..."
curl -s -X POST "$BASE_URL/rooms/$ROOM_ID/schedule/create" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"daysOfWeek": [1,2,3,4,5], "startTime": "09:00", "endTime": "18:00"}' > /dev/null

echo ""
echo "=== Test Data Created ==="
echo "Room ID: $ROOM_ID"
echo ""
echo "Run load test:"
echo "  hey -n 3000 -c 100 '$BASE_URL/rooms/$ROOM_ID/slots/list?date=2024-06-10'"
echo ""
