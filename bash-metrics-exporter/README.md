# bash-metrics-exporter

## Overview
The Bash Metrics Exporter is a Prometheus-compatible metrics exporter that collects metrics from a specified bash script and exposes them via an HTTP server. This project is designed to facilitate monitoring of system metrics in a standardized format.

## Project Structure
```
bash-metrics-exporter
├── cmd
│   └── exporter
│       └── main.go          # Entry point for the metrics exporter application
├── internal
│   └── collector
│       ├── collector.go     # Logic for collecting metrics from the bash script
│       └── collector_test.go # Unit tests for the collector functions
├── scripts
│   └── collect.sh           # Bash script that collects specific metrics
├── systemd
│   └── bash-metrics-exporter.service # Systemd service configuration
├── Dockerfile                # Instructions to build a Docker image for the exporter
├── go.mod                    # Go module definition file
├── LICENSE                   # Licensing information for the project
├── Makefile                  # Build instructions and commands for the project
└── README.md                 # Documentation for the project
```

## Getting Started

### Prerequisites
- Go 1.16 or later
- Docker (optional, for containerization)
- Systemd (for running as a service)

### Building the Project
To build the project, navigate to the root directory of the project and run:
```
make build
```

### Running the Exporter
You can run the exporter directly using the following command:
```
go run cmd/exporter/main.go
```

Alternatively, you can run it as a systemd service. First, copy the service file to the systemd directory:
```
sudo cp systemd/bash-metrics-exporter.service /etc/systemd/system/
```
Then, enable and start the service:
```
sudo systemctl enable bash-metrics-exporter
sudo systemctl start bash-metrics-exporter
```

### Docker
To build and run the exporter in a Docker container, use the following command:
```
docker build -t bash-metrics-exporter .
docker run -p 8080:8080 bash-metrics-exporter
```

### License
This project is licensed under the MIT License. See the LICENSE file for more details.

## Contributing
Contributions are welcome! Please open an issue or submit a pull request for any improvements or bug fixes.