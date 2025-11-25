#!/bin/bash

# Monitor disk space and alert if below threshold

PATH_TO_CHECK="${1:-/}"
THRESHOLD="${2:-10}"

echo "Checking disk space for $PATH_TO_CHECK..."

# Get disk usage percentage (remove % sign)
USAGE=$(df -h "$PATH_TO_CHECK" | tail -1 | awk '{print $5}' | sed 's/%//')
FREE=$((100 - USAGE))

echo "Disk usage: ${USAGE}%"
echo "Free space: ${FREE}%"

if [ "$FREE" -lt "$THRESHOLD" ]; then
    echo ""
    echo "⚠ ALERT: Free disk space is below ${THRESHOLD}%!"
    exit 1
else
    echo ""
    echo "✓ Disk space is adequate (${FREE}% free)"
    exit 0
fi
