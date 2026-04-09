.PHONY: up build down test test-unit test-integration test-cover seed lint clean logs

# Запуск проекта со всеми зависимостями
up:
	docker-compose up --build

# Пересобрать и поднять
build:
	docker-compose up --build -d

# Остановить
down:
	docker-compose down -v

# Запустить все тесты
test:
	docker-compose --profile test run --rm test

# Запустить только unit тесты
test-unit:
	docker-compose --profile test run --rm test go test -v ./tests/unit/...

# Запустить только интеграционные тесты
test-integration:
	docker-compose --profile test run --rm test go test -v ./tests/integration/...

# Тесты с покрытием
test-cover:
	docker-compose --profile test run --rm test sh -c "go test -coverprofile=coverage.out ./tests/unit/... ./tests/integration/... && go tool cover -html=coverage.out -o coverage.html"

# Наполнение БД тестовыми данными (запускать когда app поднят)
seed:
	docker run --rm --network test-backend-sneper-breeze_default -v "$(shell pwd)":/app -w /app golang:1.21-alpine sh -c "BASE_URL=http://app:8080 go run ./cmd/seed"

# Линтинг
lint:
	docker-compose --profile test run --rm test sh -c "go fmt ./... && go vet ./..."

# Очистить volumes
clean:
	docker-compose down -v

# Логи
logs:
	docker-compose logs -f
