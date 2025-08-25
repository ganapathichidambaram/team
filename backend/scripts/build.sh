#!/bin/bash

echo "Building Jira Multi-User API..."

# Build the application
go build -o bin/jira-api cmd/server/main.go

echo "Build completed. Binary created at bin/jira-api"
