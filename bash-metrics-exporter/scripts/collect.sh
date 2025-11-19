#!/bin/bash

# Collect metrics from the system and output in Prometheus format

# Example metric: CPU usage
cpu_usage=$(top -bn1 | grep "Cpu(s)" | sed "s/.*, *\([0-9.]*\)%* id.*/\1/" | awk '{print 100 - $1}')
echo "cpu_usage ${cpu_usage}"

# Example metric: Memory usage
mem_total=$(grep MemTotal /proc/meminfo | awk '{print $2}')
mem_free=$(grep MemFree /proc/meminfo | awk '{print $2}')
mem_used=$((mem_total - mem_free))
echo "memory_usage ${mem_used}"

# Add more metrics as needed
