.PHONY: build test vet proto up down logs frontend

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f --tail=200

frontend:
	cd frontend && npm install && npm run build
