.PHONY: up down db run build test tidy psql hurl-test hurl-skenario

up:
	docker compose up -d postgres

down:
	docker compose down

db: up

run: up
	go run .

build:
	go build -o bin/api .

test:
	go test ./...

hurl-test:
	hurl --test test_api/api.hurl

hurl-skenario:
	docker compose exec -T postgres psql -U postgres -d hello -c 'TRUNCATE products RESTART IDENTITY;'
	hurl --test test_api/skenario.hurl

tidy:
	go mod tidy

psql: up
	docker compose exec postgres psql -U postgres -d hello
