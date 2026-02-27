.PHONY: build run test migrate-up migrate-down clean

build:
	docker-compose build

run:
	docker-compose up

test:
	go test ./... -v

migrate-up:
	docker-compose exec db migrate -path=/migrations -database postgres://exchanger_user:exchanger_pass@localhost:5432/exchanger_db?sslmode=disable up

migrate-down:
	docker-compose exec db migrate -path=/migrations -database postgres://exchanger_user:exchanger_pass@localhost:5432/exchanger_db?sslmode=disable down

clean:
	docker-compose down
