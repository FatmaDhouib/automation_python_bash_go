#!/bin/bash

# List the 5 largest files in a directory

DIRECTORY="${1:-.}"
COUNT="${2:-5}"

if [ ! -d "$DIRECTORY" ]; then
    echo "Directory $DIRECTORY does not exist"
    exit 1
fi

echo "Top $COUNT largest files in $DIRECTORY:"
echo "----------------------------------------"

# Find files, sort by size, and display top N
find "$DIRECTORY" -maxdepth 1 -type f -exec ls -lh {} \; | \
    awk '{print $5 "\t" $9}' | \
    sort -hr | \
    head -n "$COUNT"
