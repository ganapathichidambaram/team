#!/bin/bash

echo "Starting Jira Multi-User API..."

# Check if config file exists
if [ ! -f "configs/config.yaml" ]; then
    echo "Error: configs/config.yaml not found"
    exit 1
fi

# Check if .env file exists
if [ ! -f ".env" ]; then
    echo "Warning: .env file not found. Make sure environment variables are set."
fi

# Run the application
./bin/jira-api
