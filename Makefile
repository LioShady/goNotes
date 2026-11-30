COMPOSE = docker compose -f services.txt

.PHONY: test test-integration infra-up infra-down

test:
	go test ./...

test-integration:
	docker compose -f services.txt up -d postgres redis rabbitmq
	go test -tags=integration -count=1 -timeout=5m ./services/...

infra-up:
	$(COMPOSE) up -d postgres redis rabbitmq
	@echo "waiting for infra..."
	@sleep 5

infra-down:
	$(COMPOSE) down -v