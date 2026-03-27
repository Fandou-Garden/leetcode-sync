.PHONY: all build clean release

APP_NAME=leetcode-sync
RELEASE_DIR=release

all: build

build:
	go build -o $(APP_NAME) main.go

release:
	mkdir -p $(RELEASE_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(RELEASE_DIR)/$(APP_NAME)-darwin-amd64
	GOOS=darwin GOARCH=arm64 go build -o $(RELEASE_DIR)/$(APP_NAME)-darwin-arm64
	GOOS=linux GOARCH=amd64 go build -o $(RELEASE_DIR)/$(APP_NAME)-linux-amd64
	GOOS=windows GOARCH=amd64 go build -o $(RELEASE_DIR)/$(APP_NAME)-windows-amd64.exe

clean:
	rm -rf $(RELEASE_DIR)
	rm -f $(APP_NAME)
