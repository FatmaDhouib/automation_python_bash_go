#!/bin/bash

# Clean log files older than 7 days

LOG_DIR="${1:-/var/log/myapp}"
DAYS="${2:-7}"

if [ ! -d "$LOG_DIR" ]; then
    echo "Directory $LOG_DIR does not exist"
    exit 1
fi

echo "Cleaning logs older than $DAYS days in $LOG_DIR"

# Find and delete files older than specified days
DELETED=$(find "$LOG_DIR" -type f -mtime +$DAYS -delete -print | wc -l)

echo "Total files deleted: $DELETED"
