#!/bin/bash

# Test code execution
echo "Testing code execution..."

# Get token (you'll need to replace this with a real token)
TOKEN="$1"

if [ -z "$TOKEN" ]; then
  echo "Usage: ./test_execute.sh YOUR_JWT_TOKEN"
  exit 1
fi

# Execute code
echo "Submitting code execution..."
curl -X POST http://localhost:8080/api/execute \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"language":"javascript","code":"console.log(\"Hello from test!\")"}' \
  -v

echo -e "\n\nWaiting 3 seconds for execution..."
sleep 3

echo -e "\nChecking execution history..."
curl -X GET "http://localhost:8080/api/executions?page=1&limit=5" \
  -H "Authorization: Bearer $TOKEN" | jq '.'
