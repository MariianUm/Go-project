.PHONY: build up down logs

build:
	docker compose build   

up:
	docker compose up -d   

down:
	docker compose down     

logs:
	docker compose logs -f 

test:
	go test ./...

clean:
	docker compose down -v  # БЕЗ ДЕФИСА!.PHONY: build up down logs


