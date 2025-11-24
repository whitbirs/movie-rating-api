.PHONY: docker-up docker-down test-e2e help

help:
	@echo "Available targets:"
	@echo "  docker-up   - Build and start all containers, wait for health checks"
	@echo "  docker-down - Stop and clean up containers"
	@echo "  test-e2e    - Run end-to-end tests"

docker-up:
	@echo "Building and starting containers..."
	docker compose up -d --build
	@echo "Waiting for services to be healthy..."
	@timeout=60; \
	while [ $$timeout -gt 0 ]; do \
		if docker compose ps | grep -q "healthy"; then \
			echo "Database is healthy"; \
			break; \
		fi; \
		sleep 2; \
		timeout=$$((timeout - 2)); \
	done; \
	sleep 5; \
	if curl -f http://localhost:8080/healthz > /dev/null 2>&1; then \
		echo "All services are up and healthy"; \
	else \
		echo "Services started but health check endpoint not ready yet"; \
	fi

docker-down:
	@echo "Stopping and removing containers..."
	docker compose down -v
	@echo "Containers stopped and volumes removed"

test-e2e:
	@echo "Running end-to-end tests..."
	@if [ ! -f .env ]; then \
		echo "Warning: .env file not found. Creating from .env.example..."; \
		cp .env.example .env 2>/dev/null || true; \
	fi
	@chmod +x e2e-test.sh
	@./e2e-test.sh
