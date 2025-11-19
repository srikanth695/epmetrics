# Bash Metrics Exporter

## Overview
The Bash Metrics Exporter is a lightweight service designed to collect metrics from a Bash script and expose them in a format compatible with Prometheus. This project is built in Go and can be run as a service on Rocky Linux 9.5.

## Features
- Executes a specified Bash script to gather metrics.
- Exposes metrics over HTTP for Prometheus scraping.
- Can be run as a systemd service for easy management.

## Getting Started

### Prerequisites
- Go 1.16 or later
- Rocky Linux 9.5
- Prometheus for scraping metrics

### Installation
1. Clone the repository:
   ```
   git clone https://github.com/yourusername/bash-metrics-exporter.git
   cd bash-metrics-exporter
   ```

2. Build the project:
   ```
   make build
   ```

3. Install the systemd service:
   Copy the `bash-metrics-exporter.service` file to `/etc/systemd/system/`:
   ```
   sudo cp systemd/bash-metrics-exporter.service /etc/systemd/system/
   ```

4. Start the service:
   ```
   sudo systemctl start bash-metrics-exporter
   sudo systemctl enable bash-metrics-exporter
   ```

### Usage
Once the service is running, you can access the metrics at:
```
http://localhost:8080/metrics
```

### Running Tests
To run the tests for the collector:
```
make test
```

### Docker
To build the Docker image:
```
make docker
```

## Contributing
Contributions are welcome! Please open an issue or submit a pull request for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for details.