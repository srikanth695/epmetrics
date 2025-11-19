FROM golang:1.20 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY scripts/ ./scripts/

RUN go build -o bash-metrics-exporter ./cmd/exporter/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/bash-metrics-exporter .

CMD ["./bash-metrics-exporter"]