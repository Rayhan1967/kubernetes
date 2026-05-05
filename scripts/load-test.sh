#!/bin/bash

echo "=== DevOps App Load Test ==="
echo "Starting load test to trigger high request rate alert..."
echo ""

TARGET="${1:-http://localhost:8080}"
DURATION="${2:-60}"

echo "Target: $TARGET"
echo "Duration: $DURATION seconds"
echo ""

if command -v hey &> /dev/null; then
    hey -z $DURATION -c 50 "$TARGET/" &
    PID=$!
    echo "Load test started with PID: $PID"
else
    echo "Installing hey for load testing..."
    GO111MODULE=on go install github.com/rakyll/hey@latest

    if [ $? -eq 0 ]; then
        hey -z $DURATION -c 50 "$TARGET/" &
        PID=$!
        echo "Load test started with PID: $PID"
    else
        echo "Falling back to curl..."
        for i in $(seq 1 100); do
            curl -s "$TARGET/" > /dev/null &
        done
        echo "100 parallel requests sent"
    fi
fi

echo ""
echo "Waiting for metrics to be scraped by Prometheus..."
sleep 20

echo ""
echo "Checking metrics in Prometheus..."
echo "Run: curl http://localhost:9090/api/v1/query?query=rate\(app_requests_total\[5m\]\)"