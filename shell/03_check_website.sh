#!/bin/bash

# Check website availability

URL="${1:-https://example.com}"

echo "Checking $URL..."

# Use curl to check HTTP status
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$URL" --connect-timeout 10)

if [ "$HTTP_CODE" -eq 200 ]; then
    echo "✓ Website $URL is accessible (HTTP $HTTP_CODE)"
    exit 0
else
    echo "✗ Website $URL returned HTTP $HTTP_CODE"
    exit 1
fi
