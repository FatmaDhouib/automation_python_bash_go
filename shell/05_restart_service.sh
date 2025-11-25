#!/bin/bash

# Restart a system service

SERVICE="${1:-nginx}"

echo "Restarting service: $SERVICE"

# Try systemctl first
if command -v systemctl &> /dev/null; then
    sudo systemctl restart "$SERVICE"
    if [ $? -eq 0 ]; then
        echo "✓ Service $SERVICE restarted successfully"
        exit 0
    else
        echo "✗ Failed to restart service"
        exit 1
    fi
# Fall back to service command
elif command -v service &> /dev/null; then
    sudo service "$SERVICE" restart
    if [ $? -eq 0 ]; then
        echo "✓ Service $SERVICE restarted successfully"
        exit 0
    else
        echo "✗ Failed to restart service"
        exit 1
    fi
else
    echo "✗ No service management tool found"
    exit 1
fi
