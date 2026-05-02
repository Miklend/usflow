.PHONY: up down logs api bot webapp migrate-up migrate-down test

up:
	docker compose up -d --build

down:
	docker compose down -v

logs:
	docker compose logs -f --tail=200

api:
	docker compose up --build usflow-api

bot:
	docker compose up --build usflow-bot

webapp:
	docker compose up --build usflow-webapp

migrate-up:
	docker compose --profile tools run --rm migrate up

migrate-down:
	docker compose --profile tools run --rm migrate down 1

test:
	cd services/api && GOCACHE=/tmp/usflow-gocache GOMODCACHE=/tmp/usflow-gomod go test ./...

