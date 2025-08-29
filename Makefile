APP_NAME := dbz
CMD_DIR := ./cmd/database
MAIN_FILE := $(CMD_DIR)/main.go

.PHONY: all build run run-dev test clean

all: build

build:
	go build -o $(APP_NAME) $(MAIN_FILE)

run: build
	./$(APP_NAME) $(ARGS)

run-dev: build
	./$(APP_NAME) mydb.db

# Allow argument forwarding: make run ARGS="mydb.db"
%:
	@:

test:
	go test ./...

clean:
	rm -f $(APP_NAME)