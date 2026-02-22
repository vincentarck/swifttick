.PHONY: run build test docker-up docker-down migrate clean

# Application
run:
	go run cmd/server/main.go

build:
	go build -o bin/swifttick cmd/server/main.go

test:
	go test -v ./...

test-race:
	go test -race -v ./...

test-integration:
	go test -tags=integration -v ./...

# Docker
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Database
migrate:
	@echo "Migrations run automatically via docker-entrypoint-initdb.d"

psql:
	docker exec -it swifttick-db psql -U swifttick -d swifttick

# Cleanup
clean:
	rm -rf bin/
	docker-compose down -v
