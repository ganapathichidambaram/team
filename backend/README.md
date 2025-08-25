# Jira Multi-User API

A comprehensive Go-based REST API for managing multiple users' Jira data with advanced filtering and progress tracking capabilities.

## Features

- **Multi-User Support**: Configure multiple users in YAML with roles and teams
- **Advanced Filtering**: Filter by status, priority, issue type, teams, roles
- **Progress Tracking**: User activity monitoring and progress summaries
- **Flexible Configuration**: YAML-based configuration with environment variable overrides
- **Health Checks**: Built-in health checking endpoints
- **Structured Logging**: Comprehensive logging with Zap
- **Graceful Shutdown**: Proper server lifecycle management

## Quick Start

### Prerequisites

- Go 1.21+
- Jira Cloud instance with API access
- Valid Jira API token

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and fill in your Jira credentials
3. Update `configs/config.yaml` with your users and project settings
4. Build and run:
```
chmod +x scripts/build.sh
./scripts/build.sh
chmod +x scripts/run.sh
./scripts/run.sh
```

### Docker

```
docker build -t jira-api .
docker run -p 8080:8080 –env-file .env jira-api
```


## API Endpoints

### Multi-User Endpoints

- `GET /api/v1/jira/users/backlogs` - Get multiple users' backlogs
- `GET /api/v1/jira/users/progress` - Get all users' progress

### Individual User Endpoints

- `GET /api/v1/jira/user/{username}/backlog` - Get user's backlog
- `GET /api/v1/jira/user/{username}/activity` - Get user's activity

### Traditional Endpoints

- `GET /api/v1/jira/features` - Get project features (epics)
- `GET /api/v1/jira/team-backlog` - Get team backlog

### Health Check

- `GET /health` - Service health check

## Query Parameters

- `usernames` - Comma-separated list of usernames
- `team` - Filter by team name
- `role` - Filter by role
- `status` - Filter by issue status
- `priority` - Filter by priority
- `activity_days` - Number of days for activity tracking (default: 7)
- `max_results` - Maximum number of results (default: 100)

## Configuration

Edit `configs/config.yaml` to configure:

- Server settings
- Jira connection details
- User definitions with roles and teams
- Query configurations
- CORS settings

## Environment Variables

Required:
- `JIRA_USER` - Your Jira email
- `JIRA_API_TOKEN` - Your Jira API token

Optional:
- `JIRA_HOST` - Override config file
- `JIRA_PROJECT_KEY` - Override config file
- `SERVER_PORT` - Override server port
- `LOG_LEVEL` - Set logging level

## Example Usage

1. Get all users’ backlogs

```
curl “http://localhost:8080/api/v1/jira/users/backlogs”
```

2. Get specific users’ data

```
curl “http://localhost:8080/api/v1/jira/users/backlogs?usernames=john.doe,jane.smith”
```

3. Get team data

```
curl “http://localhost:8080/api/v1/jira/users/backlogs?team=API Team”
```

4. Get user’s backlog with filters

```
curl “http://localhost:8080/api/v1/jira/user/john.doe/backlog?status=To Do&priority=High”
```

5. Get user’s activity

```
curl “http://localhost:8080/api/v1/jira/user/jane.smith/activity?activity_days=14”
```