.PHONY: tidy build run test up down logs seed lint

tidy:
	go mod tidy

build:
	go build -o bin/privgraph ./cmd/api

run: build
	./bin/privgraph

test:
	go test ./...

up:
	docker compose up -d --build

down:
	docker compose down -v

logs:
	docker compose logs -f api

seed:
	./scripts/seed.sh

lint:
	go vet ./...
