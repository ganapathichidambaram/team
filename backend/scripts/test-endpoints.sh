#!/bin/bash

# Test script for Jira API endpoints
BASE_URL="http://localhost:8080"

echo "Testing Jira API endpoints..."
echo "=============================="

# Test health check
echo "1. Testing health check..."
curl -s "$BASE_URL/health" | jq '.'

# Test debug endpoint
echo -e "\n2. Testing debug endpoint..."
curl -s "$BASE_URL/debug/jira-fields" | jq '.'

# Test features endpoint
echo -e "\n3. Testing features endpoint..."
curl -s "$BASE_URL/api/v1/jira/features?max_results=2" | jq '.'

# Test team backlog endpoint
echo -e "\n4. Testing team backlog endpoint..."
curl -s "$BASE_URL/api/v1/jira/team-backlog?max_results=2" | jq '.'

# Test users backlogs endpoint
echo -e "\n5. Testing users backlogs endpoint..."
curl -s "$BASE_URL/api/v1/jira/users/backlogs?max_results=2" | jq '.'

# Test users progress endpoint
echo -e "\n6. Testing users progress endpoint..."
curl -s "$BASE_URL/api/v1/jira/users/progress?max_results=2" | jq '.'

echo -e "\n=============================="
echo "Endpoint testing completed!"
