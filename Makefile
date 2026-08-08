BINARY_NAME = app
BUILD_DIR = bin

-include .env
export

DB_URL = mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

# MAIN TARGETS
.PHONY: build run clean test

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/app

run: build
	$(BUILD_DIR)/$(BINARY_NAME) $(ARGS)

clean:
	rm -rf $(BUILD_DIR)

test:
	go test -v ./...

#MIGRATIONS
.PHONY: migrate-up migrate-down migrate-force migrate-create migrate-status

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-down-all:
	migrate -path migrations -database "$(DB_URL)" down

migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(VERSION)

migrate-create:
	migrate create -ext sql -dir migrations -seq $(NAME)

migrate-status:
	migrate -path migrations -database "$(DB_URL)" version

migrate-reset: migrate-down-all migrate-up