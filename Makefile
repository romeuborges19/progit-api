SQLC  := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
SWAG  := go run github.com/swaggo/swag/cmd/swag@v1.16.6
GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.30.2

.PHONY: run generate docs migrate test

run:
	go run .

generate:
	$(SQLC) generate

docs:
	$(SWAG) init

migrate:
	$(GOOSE) up

test:
	./scripts/test.sh
