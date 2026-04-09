# Room Booking Service

Микросервис бронирования переговорок с JWT авторизацией.

**Go 1.21 + Echo + PostgreSQL + Docker**

## Запуск

```bash
make up
```

Сервис на http://localhost:8080

## Makefile

```bash
make up              # запуск проекта со всеми зависимостями
make build          # пересобрать и поднять в фоне
make down           # остановить
make test           # все тесты
make test-unit      # только unit тесты
make test-cover     # тесты с покрытием
make seed           # наполнение БД тестовыми данными
make lint           # проверка кода
make clean          # очистить volumes
make logs           # посмотреть логи
```

## API

### Auth

```bash
# Тестовый логин (фиксированные UUID для ролей)
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}'

# Регистрация / логин
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email": "test@test.com", "password": "123", "role": "user"}'
```

### Rooms

```bash
# Список комнат
curl http://localhost:8080/rooms/list \
  -H "Authorization: Bearer <token>"

# Создать комнату (только admin)
curl -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer <admin_token>" \
  -H "Content-Type: application/json" \
  -d '{"name": "Переговорная 1"}'
```

### Schedules

```bash
# Создать расписание (только admin)
# daysOfWeek: 1=Пн, 7=Вс
curl -X POST http://localhost:8080/rooms/<roomId>/schedule/create \
  -H "Authorization: Bearer <admin_token>" \
  -H "Content-Type: application/json" \
  -d '{"daysOfWeek": [1,2,3,4,5], "startTime": "09:00", "endTime": "18:00"}'
```

### Slots

```bash
# Доступные слоты на дату
curl "http://localhost:8080/rooms/<roomId>/slots/list?date=2024-06-15" \
  -H "Authorization: Bearer <token>"
```

### Bookings

```bash
# Забронировать
curl -X POST http://localhost:8080/bookings/create \
  -H "Authorization: Bearer <user_token>" \
  -H "Content-Type: application/json" \
  -d '{"slotId": "<uuid>", "createConferenceLink": true}'

# Мои брони (user)
curl http://localhost:8080/bookings/my \
  -H "Authorization: Bearer <user_token>"

# Все брони с пагинацией (admin)
curl "http://localhost:8080/bookings/list?page=1&pageSize=20" \
  -H "Authorization: Bearer <admin_token>"

# Отменить бронь (user, только свою)
curl -X POST http://localhost:8080/bookings/<bookingId>/cancel \
  -H "Authorization: Bearer <user_token>"
```

## Права доступа

| | anonymous | user | admin |
|---|---|---|---|
| /rooms/list | ❌ | ✅ | ✅ |
| /rooms/create | ❌ | ❌ | ✅ |
| /rooms/{id}/schedule/create | ❌ | ❌ | ✅ |
| /rooms/{id}/slots/list | ❌ | ✅ | ✅ |
| /bookings/create | ❌ | ✅ | ❌ |
| /bookings/list | ❌ | ❌ | ✅ |
| /bookings/my | ❌ | ✅ | ❌ |
| /bookings/{id}/cancel | ❌ | ✅ | ❌ |

## Как это работает

**Слоты генерируются при запросе.** Не хранятся заранее. При запросе `GET /rooms/{id}/slots/list`:
1. Проверяем расписание комнаты
2. Генерируем 30-минутные слоты из расписания
3. Сохраняем в БД (для возможности бронирования)
4. Возвращаем только свободные

**Conference link** — mock-сервис, который возвращает рандомный URL. В проде можно подменить на реальный HTTP-клиент через интерфейс.

**Идемпотентная отмена** — повторный cancel на уже отменённой брони вернёт 200, а не ошибку.

## Тесты

```bash
make test
```

## Структура

```
cmd/server/main.go       # Entry point
internal/
  handler/              # HTTP (только обработка запросов)
  service/              # Бизнес-логика
  repository/           # SQL запросы
  model/               # Структуры данных
  middleware/          # JWT auth
pkg/
  jwt/                 # Токены
  password/            # bcrypt
  apierror/            # Ошибки API
```

## Env

| Переменная | По умолчанию |
|---|---|
| DB_HOST | postgres |
| DB_PORT | 5432 |
| DB_USER | postgres |
| DB_PASSWORD | postgres |
| DB_NAME | room_booking |
| PORT | 8080 |

## TODO

- Нет graceful shutdown
- Нет логирования запросов
