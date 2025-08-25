package services

import (
	"context"
	"jira-multi-user-api/internal/models"
	"time"
)

type JiraService interface {
	// Core Jira operations
	ValidateConnection(ctx context.Context) error
	SearchIssues(ctx context.Context, jql string, fields []string, maxResults int, startAt int) ([]interface{}, error)
	GetProjectInfo(ctx context.Context, projectKey string) (*interface{}, error)
	GetUserInfo(username string) (*models.UserInfo, error)
	GetJiraBrowseBaseURL() string

	// User-specific operations
	GetUserBacklog(ctx context.Context, username string, filters *models.FilterOptions) ([]models.EnhancedIssue, error)
	GetUserActivity(ctx context.Context, username string, filters *models.FilterOptions) ([]models.EnhancedIssue, error)
	GetUserWorklogAnalysis(ctx context.Context, username string, filters *models.FilterOptions) (*models.UserActivityResponse, error)

	// Team operations
	GetMultiUserBacklogs(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error)
	GetAllUsersProgress(ctx context.Context, filters *models.FilterOptions) ([]models.EnhancedIssue, error)
	GetTeamBacklog(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error)
	GetTeamBacklogGrouped(ctx context.Context, params *models.QueryParams) (*models.TeamBacklogResponse, error)

	// Feature operations
	GetFeatures(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error)
	CountFeatures(ctx context.Context, params *models.QueryParams) (int, error)

	// Worklog analysis
	GetIssueWorklog(ctx context.Context, issueKey string) (*models.WorklogSummary, error)
	GetUserTimeAnalysis(ctx context.Context, username string, filters *models.FilterOptions) (*models.TimeAnalysis, error)
	CalculateWorklogBreakdown(ctx context.Context, username string, days int) (*models.WorklogSummary, error)

	// New worklog methods for updates tab
	GetWorklogUpdates(ctx context.Context, params *models.WorklogQueryParams) (*models.WorklogResponse, error)
	GetUserWorklogs(ctx context.Context, username string, startDate, endDate time.Time) ([]models.WorklogUpdateRecord, error)
	GetAllUsersWorklogs(ctx context.Context, startDate, endDate time.Time) ([]models.WorklogUpdateRecord, error)
}

type CacheService interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl int) error
	Delete(key string) error
	Clear() error
}

type MetricsService interface {
	IncrementCounter(name string, labels map[string]string)
	RecordDuration(name string, duration float64, labels map[string]string)
	RecordGauge(name string, value float64, labels map[string]string)
}
