#!/bin/bash

# Add a cron job to execute a script daily at 2 AM

if [ $# -lt 1 ]; then
    echo "Usage: $0 <script_path> [schedule]"
    echo "Default schedule: 0 2 * * * (Daily at 2 AM)"
    exit 1
fi

SCRIPT_PATH="$1"
SCHEDULE="${2:-0 2 * * *}"

if [ ! -f "$SCRIPT_PATH" ]; then
    echo "Error: Script $SCRIPT_PATH does not exist"
    exit 1
fi

# Make script executable
chmod +x "$SCRIPT_PATH"

# Get absolute path
ABS_PATH=$(realpath "$SCRIPT_PATH")

# Create cron entry
CRON_ENTRY="$SCHEDULE $ABS_PATH"

# Check if entry already exists
crontab -l 2>/dev/null | grep -q "$ABS_PATH"
if [ $? -eq 0 ]; then
    echo "Cron job for $ABS_PATH already exists"
    exit 0
fi

# Add new cron job
(crontab -l 2>/dev/null; echo "$CRON_ENTRY") | crontab -

if [ $? -eq 0 ]; then
    echo "✓ Cron job added successfully:"
    echo "  Schedule: $SCHEDULE (Daily at 2 AM)"
    echo "  Script: $ABS_PATH"
    exit 0
else
    echo "✗ Failed to add cron job"
    exit 1
fi
