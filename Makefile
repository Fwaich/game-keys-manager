BINARY_NAME = app
BUILD_DIR = bin

.PHONY: build run clean

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/app

run: build
	$(BUILD_DIR)/$(BINARY_NAME) $(ARGS)

clean:
	rm -rf $(BUILD_DIR)

test:
	go test -v ./...