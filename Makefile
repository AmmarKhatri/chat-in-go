# Chat System Makefile

.PHONY: build start stop logs test stress-test clean

# Build and start services
build:
	docker-compose build

start:
	docker-compose up -d

stop:
	docker-compose down

restart: stop start

# View logs
logs:
	docker-compose logs -f

logs-app:
	docker-compose logs -f chat-app

logs-db:
	docker-compose logs -f cassandra

# Health check
health:
	curl -s http://localhost:8080/health | jq .

# Build stress test tool
build-stress:
	cd stress-test && go mod tidy && go build -o websocket-stress .

# Run different stress test scenarios
stress-light: build-stress
	./stress-test/websocket-stress -clients 10 -duration 30s -rate 1

stress-medium: build-stress
	./stress-test/websocket-stress -clients 50 -duration 60s -rate 2

stress-heavy: build-stress
	./stress-test/websocket-stress -clients 100 -duration 120s -rate 5

stress-extreme: build-stress
	./stress-test/websocket-stress -clients 500 -duration 180s -rate 10

# Custom stress test
stress-custom: build-stress
	@echo "Usage: make stress-custom CLIENTS=100 DURATION=60s RATE=3"
	./stress-test/websocket-stress -clients $(or $(CLIENTS),50) -duration $(or $(DURATION),60s) -rate $(or $(RATE),2)

# Monitor system resources during stress test
monitor:
	@echo "Monitoring Docker container resources..."
	docker stats chat-go-app chat-cassandra

# Clean up
clean:
	docker-compose down -v
	docker system prune -f
	rm -f stress-test/websocket-stress

# Full reset
reset: clean
	docker-compose build --no-cache
	docker-compose up -d

# Development helpers
dev-restart: stop build start logs-app

# Database operations
db-shell:
	docker exec -it chat-cassandra cqlsh

db-schema:
	docker exec -it chat-cassandra cqlsh -e "DESCRIBE KEYSPACE chat_system;"

db-messages:
	docker exec -it chat-cassandra cqlsh -e "USE chat_system; SELECT * FROM direct_messages LIMIT 10;"

db-count:
	docker exec -it chat-cassandra cqlsh -e "USE chat_system; SELECT COUNT(*) FROM direct_messages;"