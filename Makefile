.PHONY: run build install clean

run:
	go run ./cmd

build:
	go build -o ./bin/expense-tracker.exe ./cmd

install:
	go install ./cmd

clean:
	rmdir ./bin 