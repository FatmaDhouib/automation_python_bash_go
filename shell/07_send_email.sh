#!/bin/bash

# Send alert email

if [ $# -lt 3 ]; then
    echo "Usage: $0 <to_email> <subject> <message>"
    exit 1
fi

TO_EMAIL="$1"
SUBJECT="$2"
MESSAGE="$3"

# Check if mail command is available
if command -v mail &> /dev/null; then
    echo "$MESSAGE" | mail -s "$SUBJECT" "$TO_EMAIL"
    if [ $? -eq 0 ]; then
        echo "✓ Email sent successfully to $TO_EMAIL"
        exit 0
    else
        echo "✗ Failed to send email"
        exit 1
    fi
elif command -v sendmail &> /dev/null; then
    # Use sendmail as alternative
    (
        echo "To: $TO_EMAIL"
        echo "Subject: $SUBJECT"
        echo ""
        echo "$MESSAGE"
    ) | sendmail -t
    echo "✓ Email sent via sendmail to $TO_EMAIL"
    exit 0
else
    echo "✗ No mail command found. Install mailutils or sendmail"
    echo "On Ubuntu/Debian: sudo apt install mailutils"
    echo "On RHEL/CentOS: sudo yum install mailx"
    exit 1
fi
