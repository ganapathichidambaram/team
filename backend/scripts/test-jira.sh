#!/bin/bash

# Load environment variables
source .env

echo "Testing Jira connection..."
echo "Host: $JIRA_HOST"
echo "User: $JIRA_USER"
echo "Project: $JIRA_PROJECT_KEY"

# Test connection
response=$(curl -s -w "%{http_code}" -u "$JIRA_USER:$JIRA_API_TOKEN" \
  -H "Accept: application/json" \
  "https://$JIRA_HOST/rest/api/2/myself")

http_code="${response: -3}"
body="${response%???}"

echo "HTTP Status: $http_code"

if [ "$http_code" = "200" ]; then
    echo "✅ Connection successful!"
    echo "Response: $body"
else
    echo "❌ Connection failed!"
    echo "Response: $body"
fi
