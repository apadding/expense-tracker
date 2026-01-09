.PHONY: run build install clean

run:
	go run ./cmd

build:
	go build -o ./bin ./cmd

install:
	go install ./cmd