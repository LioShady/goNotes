COMPOSE_FILE = docker-compose.yaml
COMPOSE = docker compose -f $(COMPOSE_FILE)

.PHONY: up down test test-integration infra-up infra-down

# Запуск всего проекта (сборка образов и старт)
up:
	$(COMPOSE) up -d --build

# Полная остановка и удаление контейнеров и томов (БД)
down:
	$(COMPOSE) down -v

# Юнит-тесты
test:
	go test ./...

# Интеграционные тесты
test-integration: infra-up
	go test -tags=integration -count=1 -timeout=5m ./services/...
	$(MAKE) infra-down

# Поднять только инфраструктуру (БД, кеш, брокер) для локальной разработки/тестов
infra-up:
	$(COMPOSE) up -d postgres redis rabbitmq
	@echo "Waiting for infrastructure..."
	@sleep 20

# Погасить инфраструктуру и очистить тома
infra-down:
	$(COMPOSE) down -v