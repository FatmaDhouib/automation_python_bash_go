#!/bin/bash

# Count processes for a user

USERNAME="${1:-$USER}"

echo "User: $USERNAME"

# Count processes for the user
COUNT=$(ps -u "$USERNAME" 2>/dev/null | tail -n +2 | wc -l)

echo "Number of processes: $COUNT"
echo ""
echo "Process list:"
ps -u "$USERNAME"
