#!/bin/bash

# List currently logged-in users

echo "Currently logged-in users:"
who

echo ""
echo "Total users: $(who | cut -d' ' -f1 | sort -u | wc -l)"
