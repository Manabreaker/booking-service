.PHONY: up down seed swag test coverage e2e-test lint

up:
	docker-compose up -d --build

down:
	docker-compose down

seed:
	docker-compose run --rm seed

swag:
	swag init -g cmd/booking-service/main.go -o docs --parseDependency --parseInternal

test:
	go test -coverpkg=./internal/service,./internal/api/handlers ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Tests saved in coverage.html"

coverage:
    go test -coverpkg=./internal/service,./internal/api/handlers ./... -coverprofile=coverage.out
    go tool cover -func=coverage.out

e2e-test:
	go test ./internal/integration -v

lint:
	golangci-lint run ./...
