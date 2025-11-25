#!/bin/bash

# Create ZIP backup of a directory

SOURCE_DIR="${1:-/etc}"
BACKUP_PATH="${2:-/tmp/backup.zip}"

if [ ! -d "$SOURCE_DIR" ]; then
    echo "Source directory $SOURCE_DIR does not exist"
    exit 1
fi

echo "Creating backup of $SOURCE_DIR..."

# Create ZIP archive
zip -r "$BACKUP_PATH" "$SOURCE_DIR" 2>/dev/null

if [ $? -eq 0 ]; then
    SIZE=$(stat -f%z "$BACKUP_PATH" 2>/dev/null || stat -c%s "$BACKUP_PATH" 2>/dev/null)
    echo "✓ Backup created successfully: $BACKUP_PATH"
    echo "Size: $SIZE bytes"
else
    echo "✗ Error creating backup"
    exit 1
fi
