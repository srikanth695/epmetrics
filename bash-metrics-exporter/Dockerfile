FROM golang:1.20 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o bash-metrics-exporter ./cmd/exporter

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/bash-metrics-exporter .

CMD ["./bash-metrics-exporter"]