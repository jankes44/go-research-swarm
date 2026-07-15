# Go Agent Swarm Makefile
.PHONY: init build run test clean dev

init:
	go mod download
	go mod tidy

build:
	go build -o bin/swarm.exe ./cmd/swarm

run: build
	.\bin\swarm.exe --topic "AI agents 2025" --provider openai

test:
	go test ./... -v

dev:
	go run ./cmd/swarm --topic "test" --provider openai

clean:
	rm -rf bin/
	go clean

api:
	go run ./cmd/swarm --api --port 8080
