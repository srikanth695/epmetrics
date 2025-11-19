.PHONY: all build test docker clean

all: build

build:
	go build -o bash-metrics-exporter ./cmd/exporter

test:
	go test ./internal/collector

docker:
	docker build -t bash-metrics-exporter .

clean:
	go clean
	rm -f bash-metrics-exporter