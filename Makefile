.PHONY: run build test lint docker-up docker-down tidy

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

test:
	go test ./... -v

lint:
	golangci-lint run

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

tidy:
	go mod tidy
