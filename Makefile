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
	# Вот после добавления integration тега обычные тесты стали проходить

coverage:
    go test -coverpkg=./internal/service,./internal/api/handlers ./... -coverprofile=coverage.out
    go tool cover -func=coverage.out

e2e-test:
	go test ./internal/integration -v --tags=integration # ./internal/integration/e2e_test.go:1
	# А тесты проходят вообще?

lint:
	golangci-lint run ./...
	# Может у нас версии разные?
	#	Error: can't load config: unsupported version of the configuration: "" See https://golangci-lint.run/docs/product/migration-guide for migration instructions
	#    The command is terminated due to an error: can't load config: unsupported version of the configuration: "" See https://golangci-lint.run/docs/product/migration-guide for migration instructions
	#    make: *** [lint] Error 3
