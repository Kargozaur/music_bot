.PHONY: build run

build:
	go build -o ./bin/server ./cmd/music_bot/

run:
	./bin/server
