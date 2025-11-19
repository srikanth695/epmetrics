GO_VERSION := 1.20

.PHONY: all build clean

all: build

build:
	go build -o bash-metrics-exporter ./cmd/exporter

clean:
	go clean
	rm -f bash-metrics-exporter

run: build
	./bash-metrics-exporter

test:
	go test ./internal/collector/... -v

docker:
	docker build -t bash-metrics-exporter .