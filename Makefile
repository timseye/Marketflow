.PHONY: fmt docker-build up down

fmt:
	gofumpt -w -l ./

docker-build:
	docker compose build

up:
	docker compose up -d

down:
	docker compose down
build:
	go build -o marketflow ./cmd