package services

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"jira-multi-user-api/internal/config"
	"jira-multi-user-api/internal/models"
	"jira-multi-user-api/pkg/logger"

	"github.com/andygrunwald/go-jira"
)

// escapeJQLValue properly escapes a value for use in JQL queries
func escapeJQLValue(value string) string {
	// Replace single quotes with escaped single quotes
	escaped := strings.ReplaceAll(value, "'", "''")

	// Escape only the most critical reserved JQL characters that cause syntax errors
	escaped = strings.ReplaceAll(escaped, "%", "\\u0025") // % is a reserved character that causes JQL errors
	escaped = strings.ReplaceAll(escaped, "&", "\\u0026") // & is used for AND operator
	escaped = strings.ReplaceAll(escaped, "|", "\\u007C") // | is used for OR operator
	escaped = strings.ReplaceAll(escaped, "!", "\\u0021") // ! is used for NOT operator

	return escaped
}

type jiraService struct {
	client *jira.Client
	config *config.Config
	logger logger.Logger
	// cache of Jira field display name -> field ID (e.g., "Target start" -> "customfield_12345")
	fieldNameToID map[string]string
	fieldCacheMu  sync.RWMutex
}

func NewJiraService(client *jira.Client, cfg *config.Config, logger logger.Logger) JiraService {
	return &jiraService{
		client:        client,
		config:        cfg,
		logger:        logger,
		fieldNameToID: make(map[string]string),
	}
}

// GetJiraBrowseBaseURL returns the Jira browse URL base built from config host
func (s *jiraService) GetJiraBrowseBaseURL() string {
	return "https://" + s.config.Jira.Host + "/browse/"
}

func (s *jiraService) GetUserBacklog(ctx context.Context, username string, filters *models.FilterOptions) ([]models.EnhancedIssue, error) {
	user, err := s.config.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	queryConfig := s.config.Queries.UserBacklog
	// Replace only the username placeholder
	escapedUsername := fmt.Sprintf("'%s'", escapeJQLValue(user.Username))
	jql := strings.Replace(queryConfig.JQL, "%s", escapedUsername, 1)

	// Apply filters
	jql = s.applyFilters(jql, filters)

	s.logger.Debug("Executing user backlog query",
		"username", username,
		"jql", jql)

	maxResults := s.config.Jira.MaxResults
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user backlog: %w", err)
	}

	converted := s.convertIssues(issues)

	// Add worklog data if requested
	if filters.IncludeWorklog {
		for i := range converted {
			worklog, err := s.GetIssueWorklog(ctx, converted[i].Key)
			if err == nil {
				converted[i].Worklog = worklog
			}
		}
	}

	s.logger.Info("User backlog retrieved",
		"username", username,
		"count", len(converted))

	return converted, nil
}

func (s *jiraService) GetUserActivity(ctx context.Context, username string, filters *models.FilterOptions) ([]models.EnhancedIssue, error) {
	user, err := s.config.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	activityDays := 7 // Default 7 days
	if filters != nil && filters.ActivityDays > 0 {
		activityDays = filters.ActivityDays
	}

	queryConfig := s.config.Queries.UserActivity
	// Replace the username placeholder first
	escapedUsername := fmt.Sprintf("'%s'", escapeJQLValue(user.Username))
	jql := strings.Replace(queryConfig.JQL, "%s", escapedUsername, 1)

	// Then replace the days placeholder
	jql = strings.Replace(jql, "%dd", fmt.Sprintf("%dd", activityDays), 1)

	// Apply additional filters
	jql = s.applyFilters(jql, filters)

	s.logger.Debug("Executing user activity query",
		"username", username,
		"days", activityDays,
		"jql", jql)

	maxResults := s.config.Jira.MaxResults
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user activity: %w", err)
	}

	converted := s.convertIssues(issues)

	// Add worklog data if requested
	if filters.IncludeWorklog {
		for i := range converted {
			worklog, err := s.GetIssueWorklog(ctx, converted[i].Key)
			if err == nil {
				converted[i].Worklog = worklog
			}
		}
	}

	s.logger.Info("User activity retrieved",
		"username", username,
		"count", len(converted))

	return converted, nil
}

func (s *jiraService) GetUserWorklogAnalysis(ctx context.Context, username string, filters *models.FilterOptions) (*models.UserActivityResponse, error) {
	// Get user activity issues
	issues, err := s.GetUserActivity(ctx, username, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity: %w", err)
	}

	// Get user info
	userInfo, err := s.GetUserInfo(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Calculate worklog breakdown
	worklogSummary, err := s.CalculateWorklogBreakdown(ctx, username, 30) // Last 30 days
	if err != nil {
		s.logger.Warn("Failed to calculate worklog breakdown", "username", username, "error", err)
		worklogSummary = &models.WorklogSummary{}
	}

	// Get time analysis
	timeAnalysis, err := s.GetUserTimeAnalysis(ctx, username, filters)
	if err != nil {
		s.logger.Warn("Failed to get time analysis", "username", username, "error", err)
		timeAnalysis = &models.TimeAnalysis{}
	}

	// Build activity summary
	activitySummary := s.buildProgressSummary(issues, "user_activity", "user_activity_query")

	response := &models.UserActivityResponse{
		User:         *userInfo,
		Activity:     *activitySummary,
		Worklog:      *worklogSummary,
		TimeAnalysis: *timeAnalysis,
	}

	return response, nil
}

func (s *jiraService) GetMultiUserBacklogs(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error) {
	var targetUsers []config.JiraUser

	// Determine which users to process
	if params.Usernames != "" {
		usernames := strings.Split(params.Usernames, ",")
		for _, username := range usernames {
			username = strings.TrimSpace(username)
			if user, err := s.config.GetUserByUsername(username); err == nil {
				targetUsers = append(targetUsers, *user)
			}
		}
	} else if params.Team != "" {
		// Filtering by team is not supported in current config; fallback to all active users
		targetUsers = s.config.GetAllActiveUsers()
	} else if params.Role != "" {
		// Filtering by role is not supported in current config; fallback to all active users
		targetUsers = s.config.GetAllActiveUsers()
	} else {
		targetUsers = s.config.GetAllActiveUsers()
	}

	if len(targetUsers) == 0 {
		return nil, fmt.Errorf("no users found for multi-user backlogs")
	}

	s.logger.Info("Building multi-user backlogs query",
		"user_count", len(targetUsers))

	// Build dynamic JQL using target users
	queryConfig := s.config.Queries.UserBacklog
	baseJQL := queryConfig.JQL

	// Build assignee clause from target users
	var assigneeClauses []string
	for _, user := range targetUsers {
		assigneeClauses = append(assigneeClauses, fmt.Sprintf("assignee = '%s'", escapeJQLValue(user.Username)))
	}

	if len(assigneeClauses) > 0 {
		assigneeClause := strings.Join(assigneeClauses, " OR ")
		// Replace the %s placeholder with the dynamic assignee clause
		baseJQL = strings.Replace(baseJQL, "assignee = %s", fmt.Sprintf("(%s)", assigneeClause), 1)
	}

	// Apply additional filters
	filters := &models.FilterOptions{
		Status:         params.Status,
		Priority:       params.Priority,
		IssueType:      params.IssueType,
		Project:        params.Project,
		ActivityDays:   params.ActivityDays,
		IncludeWorklog: params.IncludeWorklog,
	}
	if filters.ActivityDays == 0 {
		filters.ActivityDays = 7 // Default
	}

	jql := s.applyFilters(baseJQL, filters)

	s.logger.Debug("Executing multi-user backlogs query",
		"jql", jql,
		"users", len(targetUsers))

	maxResults := s.config.Jira.MaxResults
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, params.StartAt)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch multi-user backlogs: %w", err)
	}

	converted := s.convertIssues(issues)

	// Add worklog data if requested
	if filters.IncludeWorklog {
		for i := range converted {
			worklog, err := s.GetIssueWorklog(ctx, converted[i].Key)
			if err == nil {
				converted[i].Worklog = worklog
			}
		}
	}

	s.logger.Info("Multi-user backlogs retrieved",
		"user_count", len(targetUsers),
		"issue_count", len(converted))

	return converted, nil
}

func (s *jiraService) GetAllUsersProgress(ctx context.Context, filters *models.FilterOptions) ([]models.EnhancedIssue, error) {
	// Get all active users from config
	activeUsers := s.config.GetAllActiveUsers()
	if len(activeUsers) == 0 {
		return nil, fmt.Errorf("no active users configured")
	}

	s.logger.Info("Building all users progress query",
		"user_count", len(activeUsers))

	// Build dynamic JQL using configured users
	queryConfig := s.config.Queries.UserActivity
	baseJQL := queryConfig.JQL

	// Build assignee clause from configured users
	var assigneeClauses []string
	for _, user := range activeUsers {
		assigneeClauses = append(assigneeClauses, fmt.Sprintf("assignee = '%s'", escapeJQLValue(user.Username)))
	}

	if len(assigneeClauses) > 0 {
		assigneeClause := strings.Join(assigneeClauses, " OR ")
		// Replace the %s placeholder with the dynamic assignee clause
		baseJQL = strings.Replace(baseJQL, "assignee = %s", fmt.Sprintf("(%s)", assigneeClause), 1)
	}

	// Set default activity days if not specified
	activityDays := 7 // Default 7 days
	if filters != nil && filters.ActivityDays > 0 {
		activityDays = filters.ActivityDays
	}

	// Replace the %dd placeholder with the activity days
	baseJQL = strings.Replace(baseJQL, "%dd", fmt.Sprintf("%dd", activityDays), 1)

	// Apply additional filters
	if filters == nil {
		filters = &models.FilterOptions{}
	}
	jql := s.applyFilters(baseJQL, filters)

	s.logger.Debug("Executing all users progress query",
		"jql", jql,
		"users", len(activeUsers),
		"activity_days", activityDays)

	maxResults := s.config.Jira.MaxResults
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch all users progress: %w", err)
	}

	converted := s.convertIssues(issues)

	s.logger.Info("All users progress retrieved",
		"user_count", len(activeUsers),
		"issue_count", len(converted),
		"activity_days", activityDays)

	return converted, nil
}

func (s *jiraService) GetFeatures(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error) {
	queryConfig := s.config.Queries.Features
	// Features JQL is already complete, no placeholders to replace
	jql := queryConfig.JQL

	// Add filters
	filters := &models.FilterOptions{
		Status:    params.Status,
		Priority:  params.Priority,
		IssueType: params.IssueType,
		Project:   params.Project,
	}
	jql = s.applyFilters(jql, filters)

	s.logger.Debug("Executing features query", "jql", jql)

	maxResults := s.getMaxResults(params.MaxResults)
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, params.StartAt)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch features: %w", err)
	}

	converted := s.convertIssues(issues)
	s.logger.Info("Features retrieved", "count", len(converted))

	return converted, nil
}

// CountFeatures returns the total number of features matching the JQL and filters
func (s *jiraService) CountFeatures(ctx context.Context, params *models.QueryParams) (int, error) {
	queryConfig := s.config.Queries.Features
	jql := queryConfig.JQL
	filters := &models.FilterOptions{
		Status:    params.Status,
		Priority:  params.Priority,
		IssueType: params.IssueType,
		Project:   params.Project,
	}
	jql = s.applyFilters(jql, filters)

	// Ask Jira for only 1 issue starting at 0 to get the total from the search metadata
	options := &jira.SearchOptions{
		Fields:     []string{"summary"},
		MaxResults: 1,
		StartAt:    0,
	}
	issues, resp, err := s.client.Issue.Search(jql, options)
	if err != nil {
		return 0, fmt.Errorf("failed to count features: %w", err)
	}
	// Prefer Response.Total, fallback to slice length
	if resp != nil {
		return resp.Total, nil
	}
	return len(issues), nil
}

func (s *jiraService) GetTeamBacklog(ctx context.Context, params *models.QueryParams) ([]models.EnhancedIssue, error) {
	// Get all active users from config
	activeUsers := s.config.GetAllActiveUsers()
	if len(activeUsers) == 0 {
		return nil, fmt.Errorf("no active users configured")
	}

	s.logger.Info("Building team backlog query for active users",
		"user_count", len(activeUsers))

	// Build dynamic JQL using configured users
	queryConfig := s.config.Queries.UserBacklog
	baseJQL := queryConfig.JQL

	// Build assignee clause from configured users
	var assigneeClauses []string
	for _, user := range activeUsers {
		assigneeClauses = append(assigneeClauses, fmt.Sprintf("assignee = '%s'", escapeJQLValue(user.Username)))
	}

	if len(assigneeClauses) > 0 {
		assigneeClause := strings.Join(assigneeClauses, " OR ")
		// Replace the %s placeholder with the dynamic assignee clause
		baseJQL = strings.Replace(baseJQL, "assignee = %s", fmt.Sprintf("(%s)", assigneeClause), 1)
	}

	// Apply additional filters
	filters := &models.FilterOptions{
		Status:    params.Status,
		Priority:  params.Priority,
		IssueType: params.IssueType,
		Project:   params.Project,
	}
	jql := s.applyFilters(baseJQL, filters)

	s.logger.Debug("Executing team backlog query",
		"jql", jql,
		"users", len(activeUsers))

	maxResults := s.config.Jira.MaxResults
	issues, err := s.SearchIssues(ctx, jql, queryConfig.Fields, maxResults, params.StartAt)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch team backlog: %w", err)
	}

	converted := s.convertIssues(issues)

	// Add worklog data if requested
	if filters.IncludeWorklog {
		for i := range converted {
			worklog, err := s.GetIssueWorklog(ctx, converted[i].Key)
			if err == nil {
				converted[i].Worklog = worklog
			}
		}
	}

	s.logger.Info("Team backlog retrieved",
		"user_count", len(activeUsers),
		"issue_count", len(converted))

	return converted, nil
}

func (s *jiraService) GetTeamBacklogGrouped(ctx context.Context, params *models.QueryParams) (*models.TeamBacklogResponse, error) {
	// Get all active users from config
	activeUsers := s.config.GetAllActiveUsers()
	if len(activeUsers) == 0 {
		return nil, fmt.Errorf("no active users configured")
	}

	s.logger.Info("Building grouped team backlog query",
		"user_count", len(activeUsers))

	var userBacklogs []models.UserBacklogSummary
	totalIssues := 0

	// Get backlog for each user
	for _, user := range activeUsers {
		// Get user's backlog
		backlogIssues, err := s.GetUserBacklog(ctx, user.Username, &models.FilterOptions{
			Status:    params.Status,
			Priority:  params.Priority,
			IssueType: params.IssueType,
			Project:   params.Project,
		})
		if err != nil {
			s.logger.Warn("Failed to get backlog for user", "username", user.Username, "error", err)
			continue
		}

		// Get user's active items (items with recent updates)
		activeIssues, err := s.GetUserActivity(ctx, user.Username, &models.FilterOptions{
			Status:         params.Status,
			Priority:       params.Priority,
			IssueType:      params.IssueType,
			Project:        params.Project,
			ActivityDays:   7, // Last 7 days
			IncludeWorklog: false,
		})
		if err != nil {
			s.logger.Warn("Failed to get activity for user", "username", user.Username, "error", err)
			activeIssues = []models.EnhancedIssue{}
		}

		// Determine overall status
		status := "No Issues"
		if len(backlogIssues) > 0 {
			if len(activeIssues) > 0 {
				status = "Active"
			} else {
				status = "Backlog"
			}
		}

		// Create user info
		userInfo := models.UserInfo{
			Username:    user.Username,
			DisplayName: user.Username, // Default to username
			Email:       user.Username, // Default to username
			Role:        "Developer",   // Default role
			Team:        "Development", // Default team
			Active:      user.Active,
		}

		userBacklog := models.UserBacklogSummary{
			User:         userInfo,
			BacklogItems: backlogIssues,
			ActiveItems:  activeIssues,
			TotalBacklog: len(backlogIssues),
			TotalActive:  len(activeIssues),
			Status:       status,
		}

		userBacklogs = append(userBacklogs, userBacklog)
		totalIssues += len(backlogIssues)
	}

	response := &models.TeamBacklogResponse{
		Users:     userBacklogs,
		Total:     totalIssues,
		Generated: time.Now(),
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_team_backlog_grouped",
			QueryExecuted: "team_backlog_grouped_query",
			ResultCount:   len(userBacklogs),
		},
	}

	s.logger.Info("Grouped team backlog retrieved",
		"user_count", len(userBacklogs),
		"total_issues", totalIssues)

	return response, nil
}

func (s *jiraService) SearchIssues(ctx context.Context, jql string, fields []string, maxResults int, startAt int) ([]interface{}, error) {
	// Ensure we request target date custom fields if configured by name
	ensuredFields := make([]string, 0, len(fields)+2)
	ensuredFields = append(ensuredFields, fields...)

	// Helper to append a field if missing
	contains := func(slice []string, v string) bool {
		for _, s := range slice {
			if s == v {
				return true
			}
		}
		return false
	}

	if key := s.resolveFieldKey(s.config.Jira.FieldNames.TargetStart); key != "" {
		if !contains(ensuredFields, key) {
			ensuredFields = append(ensuredFields, key)
		}
	}
	if key := s.resolveFieldKey(s.config.Jira.FieldNames.TargetEnd); key != "" {
		if !contains(ensuredFields, key) {
			ensuredFields = append(ensuredFields, key)
		}
	}

	options := &jira.SearchOptions{
		Fields:     ensuredFields,
		MaxResults: maxResults,
		StartAt:    startAt,
	}

	issues, _, err := s.client.Issue.Search(jql, options)
	if err != nil {
		return nil, fmt.Errorf("jira search failed: %w", err)
	}

	// Convert to interface{} slice for the interface
	var result []interface{}
	for _, issue := range issues {
		result = append(result, issue)
	}

	return result, nil
}

func (s *jiraService) ValidateConnection(ctx context.Context) error {
	req, err := s.client.NewRequest("GET", "rest/api/2/myself", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(req, nil)
	var bodyStr string
	var statusCode int

	if resp != nil {
		statusCode = resp.StatusCode
		if resp.Body != nil {
			defer resp.Body.Close()
			if bodyBytes, readErr := io.ReadAll(resp.Body); readErr == nil {
				bodyStr = string(bodyBytes)
			} else {
				s.logger.Error("Failed to read response body", "error", readErr)
			}
		}
	}

	if err != nil || statusCode != 200 {
		return fmt.Errorf("Jira user validation failed (Status %d): %w\nResponse: %s", statusCode, err, bodyStr)
	}

	return nil
}

func (s *jiraService) GetProjectInfo(ctx context.Context, projectKey string) (*interface{}, error) {
	project, _, err := s.client.Project.Get(projectKey)
	if err != nil {
		return nil, err
	}

	var result interface{} = project
	return &result, nil
}

func (s *jiraService) GetUserInfo(username string) (*models.UserInfo, error) {
	user, err := s.config.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	return &models.UserInfo{
		Username:    user.Username,
		DisplayName: user.Username, // Default to username if no display name
		Email:       user.Username, // Default to username if no email
		Role:        "Developer",   // Default role
		Team:        "Development", // Default team
		Active:      user.Active,
	}, nil
}

// New methods for worklog analysis
func (s *jiraService) GetIssueWorklog(ctx context.Context, issueKey string) (*models.WorklogSummary, error) {
	worklog, _, err := s.client.Issue.GetWorklogs(issueKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get worklog for issue %s: %w", issueKey, err)
	}

	summary := &models.WorklogSummary{
		WorklogEntries:  []models.WorklogEntry{},
		DailyBreakdown:  make(map[string]models.WorklogDay),
		WeeklyBreakdown: make(map[string]models.WorklogWeek),
	}

	var totalTimeSpent int64
	for _, entry := range worklog.Worklogs {
		timeSpent := int64(entry.TimeSpentSeconds)
		totalTimeSpent += timeSpent

		// Convert jira.Time to time.Time
		var startedTime, updatedTime time.Time
		if entry.Started != nil {
			startedTime = time.Time(*entry.Started)
		}
		if entry.Updated != nil {
			updatedTime = time.Time(*entry.Updated)
		}

		worklogEntry := models.WorklogEntry{
			Author:    entry.Author.DisplayName,
			TimeSpent: timeSpent,
			Comment:   entry.Comment,
			Started:   startedTime,
			Updated:   updatedTime,
		}

		summary.WorklogEntries = append(summary.WorklogEntries, worklogEntry)

		// Add to daily breakdown
		dateKey := startedTime.Format("2006-01-02")
		if day, exists := summary.DailyBreakdown[dateKey]; exists {
			day.TimeSpent += timeSpent
			day.Issues = append(day.Issues, issueKey)
			summary.DailyBreakdown[dateKey] = day
		} else {
			summary.DailyBreakdown[dateKey] = models.WorklogDay{
				Date:      dateKey,
				TimeSpent: timeSpent,
				Issues:    []string{issueKey},
			}
		}
	}

	summary.TotalTimeSpent = totalTimeSpent

	return summary, nil
}

func (s *jiraService) GetUserTimeAnalysis(ctx context.Context, username string, filters *models.FilterOptions) (*models.TimeAnalysis, error) {
	// Get user's issues for analysis
	issues, err := s.GetUserActivity(ctx, username, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity for time analysis: %w", err)
	}

	analysis := &models.TimeAnalysis{}

	// Calculate today's work
	today := time.Now().Format("2006-01-02")
	todayWorklog := &models.WorklogDay{
		Date:      today,
		TimeSpent: 0,
		Issues:    []string{},
	}

	// Calculate this week's work
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	weekEnd := weekStart.AddDate(0, 0, 6)
	thisWeek := &models.WorklogWeek{
		WeekStart:      weekStart.Format("2006-01-02"),
		WeekEnd:        weekEnd.Format("2006-01-02"),
		TimeSpent:      0,
		Issues:         []string{},
		DailyBreakdown: make(map[string]models.WorklogDay),
	}

	// Process each issue's worklog
	for _, issue := range issues {
		if issue.Worklog != nil {
			// Add to today's work
			if day, exists := issue.Worklog.DailyBreakdown[today]; exists {
				todayWorklog.TimeSpent += day.TimeSpent
				todayWorklog.Issues = append(todayWorklog.Issues, issue.Key)
			}

			// Add to this week's work
			for date, day := range issue.Worklog.DailyBreakdown {
				dayTime, _ := time.Parse("2006-01-02", date)
				if dayTime.After(weekStart) && dayTime.Before(weekEnd.AddDate(0, 0, 1)) {
					thisWeek.TimeSpent += day.TimeSpent
					thisWeek.Issues = append(thisWeek.Issues, issue.Key)
					thisWeek.DailyBreakdown[date] = day
				}
			}
		}
	}

	todayWorklog.TimeSpentHours = float64(todayWorklog.TimeSpent) / 3600.0
	thisWeek.TimeSpentHours = float64(thisWeek.TimeSpent) / 3600.0

	analysis.Today = *todayWorklog
	analysis.ThisWeek = *thisWeek

	return analysis, nil
}

func (s *jiraService) CalculateWorklogBreakdown(ctx context.Context, username string, days int) (*models.WorklogSummary, error) {
	// Get user's issues for the specified number of days
	filters := &models.FilterOptions{
		ActivityDays:   days,
		IncludeWorklog: true,
	}

	issues, err := s.GetUserActivity(ctx, username, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity for worklog breakdown: %w", err)
	}

	summary := &models.WorklogSummary{
		WorklogEntries:  []models.WorklogEntry{},
		DailyBreakdown:  make(map[string]models.WorklogDay),
		WeeklyBreakdown: make(map[string]models.WorklogWeek),
	}

	var totalTimeSpent int64

	// Process each issue's worklog
	for _, issue := range issues {
		if issue.Worklog != nil {
			// Add worklog entries
			summary.WorklogEntries = append(summary.WorklogEntries, issue.Worklog.WorklogEntries...)

			// Add to daily breakdown
			for date, day := range issue.Worklog.DailyBreakdown {
				if existing, exists := summary.DailyBreakdown[date]; exists {
					existing.TimeSpent += day.TimeSpent
					existing.TimeSpentHours = float64(existing.TimeSpent) / 3600.0
					existing.Issues = append(existing.Issues, day.Issues...)
					summary.DailyBreakdown[date] = existing
				} else {
					summary.DailyBreakdown[date] = day
				}
				totalTimeSpent += day.TimeSpent
			}
		}
	}

	summary.TotalTimeSpent = totalTimeSpent
	summary.TotalTimeSpentHours = float64(totalTimeSpent) / 3600.0

	return summary, nil
}

// Helper methods

// func (s *jiraService) buildProjectClause() string {
// 	// For now, use the configured project key, but this can be extended
// 	// to support multiple projects from config
// 	return fmt.Sprintf("'%s'", escapeJQLValue(s.config.Jira.ProjectKey))
// }

func (s *jiraService) applyFilters(jql string, filters *models.FilterOptions) string {
	if filters == nil {
		return jql
	}

	if filters.Status != "" {
		jql += fmt.Sprintf(" AND status = '%s'", escapeJQLValue(filters.Status))
	}
	if filters.Priority != "" {
		jql += fmt.Sprintf(" AND priority = '%s'", escapeJQLValue(filters.Priority))
	}
	if filters.IssueType != "" {
		jql += fmt.Sprintf(" AND issuetype = '%s'", escapeJQLValue(filters.IssueType))
	}
	if filters.Project != "" {
		jql += fmt.Sprintf(" AND project = '%s'", escapeJQLValue(filters.Project))
	}

	return jql
}

func (s *jiraService) buildProgressSummary(issues []models.EnhancedIssue, dataSource, queryExecuted string) *models.ProgressSummary {
	metadata := models.ProgressMetadata{
		LastUpdated:   time.Now(),
		DataSource:    dataSource,
		QueryExecuted: queryExecuted,
		ResultCount:   len(issues),
	}

	return &models.ProgressSummary{
		Total:    len(issues),
		Issues:   issues,
		Metadata: metadata,
	}
}

func (s *jiraService) convertIssues(issues []interface{}) []models.EnhancedIssue {
	var converted []models.EnhancedIssue
	for _, issue := range issues {
		if jiraIssue, ok := issue.(jira.Issue); ok {
			converted = append(converted, s.convertToEnhancedIssue(jiraIssue))
		}
	}
	return converted
}

func (s *jiraService) convertToEnhancedIssue(issue jira.Issue) models.EnhancedIssue {
	enhanced := models.EnhancedIssue{
		Key:          issue.Key,
		Summary:      issue.Fields.Summary,
		Description:  issue.Fields.Description,
		Labels:       issue.Fields.Labels,
		Components:   []string{},
		CustomFields: make(map[string]interface{}),
	}

	// Handle Status safely (pointer field)
	if issue.Fields.Status != nil && issue.Fields.Status.Name != "" {
		enhanced.Status = issue.Fields.Status.Name
	}

	// Handle Priority safely (pointer field)
	if issue.Fields.Priority != nil && issue.Fields.Priority.Name != "" {
		enhanced.Priority = issue.Fields.Priority.Name
	}

	// Handle IssueType safely (struct field)
	if issue.Fields.Type.Name != "" {
		enhanced.IssueType = issue.Fields.Type.Name
	}

	// Handle Project safely (struct field)
	if issue.Fields.Project.Key != "" {
		enhanced.Project = issue.Fields.Project.Key
	}

	// Handle Created date safely (struct field)
	enhanced.Created = time.Time(issue.Fields.Created)

	// Handle Updated date safely (struct field)
	enhanced.Updated = time.Time(issue.Fields.Updated)

	// Handle assignee (pointer field)
	if issue.Fields.Assignee != nil {
		enhanced.Assignee = &models.UserInfo{
			Username:    issue.Fields.Assignee.Name,
			DisplayName: issue.Fields.Assignee.DisplayName,
			Email:       issue.Fields.Assignee.EmailAddress,
			Role:        "Developer",
			Team:        "Development",
			Active:      true,
		}
	}

	// Handle due date safely (struct field)
	if issue.Fields.Duedate != (jira.Date{}) {
		dueTime := time.Time(issue.Fields.Duedate)
		enhanced.Due = &dueTime
	}

	// Handle target dates if present in unknown fields
	// Resolve configured names to actual customfield IDs
	targetStartKey := s.resolveFieldKey(s.config.Jira.FieldNames.TargetStart)
	targetEndKey := s.resolveFieldKey(s.config.Jira.FieldNames.TargetEnd)

	if targetStartKey != "" {
		if v := issue.Fields.Unknowns[targetStartKey]; v != nil {
			if s, ok := v.(string); ok {
				if t, err := time.Parse("2006-01-02", s); err == nil {
					// reuse Due as end, add start as CustomFields
					enhanced.CustomFields["target_start"] = t
				}
			}
		}
	}
	if targetEndKey != "" {
		if v := issue.Fields.Unknowns[targetEndKey]; v != nil {
			if s, ok := v.(string); ok {
				if t, err := time.Parse("2006-01-02", s); err == nil {
					enhanced.CustomFields["target_end"] = t
				}
			}
		}
	}

	// Handle components safely (pointer field)
	if issue.Fields.Components != nil {
		for _, component := range issue.Fields.Components {
			if component != nil && component.Name != "" {
				enhanced.Components = append(enhanced.Components, component.Name)
			}
		}
	}

	// Handle progress (pointer field)
	if issue.Fields.Progress != nil {
		enhanced.Progress = &models.ProgressInfo{
			Percent:  issue.Fields.Progress.Percent,
			Total:    issue.Fields.Progress.Total,
			Progress: issue.Fields.Progress.Progress,
		}
	}

	return enhanced
}

// resolveFieldKey returns a Jira field ID for a given name or ID. If the input
// already looks like an ID (customfield_*), it is returned as-is. Otherwise we
// look up and cache the mapping via the Jira fields endpoint.
func (s *jiraService) resolveFieldKey(nameOrID string) string {
	if nameOrID == "" {
		return ""
	}
	// If already an ID, return as-is
	if strings.HasPrefix(nameOrID, "customfield_") {
		return nameOrID
	}

	// Try cache (exact and lowercase)
	s.fieldCacheMu.RLock()
	if id, ok := s.fieldNameToID[nameOrID]; ok {
		s.fieldCacheMu.RUnlock()
		return id
	}
	if id, ok := s.fieldNameToID[strings.ToLower(nameOrID)]; ok {
		s.fieldCacheMu.RUnlock()
		return id
	}
	s.fieldCacheMu.RUnlock()

	// Populate cache by fetching all fields
	type jiraField struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var fields []jiraField
	req, err := s.client.NewRequest("GET", "rest/api/2/field", nil)
	if err != nil {
		s.logger.Warn("Failed to create request for Jira fields", "error", err)
		return ""
	}
	if _, err := s.client.Do(req, &fields); err != nil {
		s.logger.Warn("Failed to fetch Jira fields", "error", err)
		return ""
	}

	s.fieldCacheMu.Lock()
	for _, f := range fields {
		if f.ID == "" || f.Name == "" {
			continue
		}
		s.fieldNameToID[f.Name] = f.ID
		s.fieldNameToID[strings.ToLower(f.Name)] = f.ID
	}
	id := s.fieldNameToID[nameOrID]
	if id == "" {
		id = s.fieldNameToID[strings.ToLower(nameOrID)]
	}
	s.fieldCacheMu.Unlock()
	return id
}

func (s *jiraService) getMaxResults(paramMax int) int {
	if paramMax > 0 {
		return paramMax
	}
	return s.config.Jira.MaxResults
}

// GetWorklogUpdates retrieves worklog entries for the specified period and users
func (s *jiraService) GetWorklogUpdates(ctx context.Context, params *models.WorklogQueryParams) (*models.WorklogResponse, error) {
	var worklogs []models.WorklogUpdateRecord
	var err error

	// Determine date range based on period
	startDate, endDate := s.getDateRangeFromPeriod(params.Period)
	if !params.StartDate.IsZero() {
		startDate = params.StartDate
	}
	if !params.EndDate.IsZero() {
		endDate = params.EndDate
	}

	// Get worklogs for specific user or all users
	if params.Username != "" {
		worklogs, err = s.GetUserWorklogs(ctx, params.Username, startDate, endDate)
	} else {
		worklogs, err = s.GetAllUsersWorklogs(ctx, startDate, endDate)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve worklogs: %w", err)
	}

	// Apply max results limit
	if params.MaxResults > 0 && len(worklogs) > params.MaxResults {
		worklogs = worklogs[:params.MaxResults]
	}

	return &models.WorklogResponse{
		Worklogs:  worklogs,
		Total:     len(worklogs),
		Period:    params.Period,
		Generated: time.Now(),
	}, nil
}

// GetUserWorklogs retrieves worklog entries for a specific user within a date range
func (s *jiraService) GetUserWorklogs(ctx context.Context, username string, startDate, endDate time.Time) ([]models.WorklogUpdateRecord, error) {
	// Build JQL query for issues with worklogs by the user in the date range
	jql := fmt.Sprintf("worklogAuthor = '%s' AND worklogDate >= '%s' AND worklogDate <= '%s' ORDER BY updated DESC",
		escapeJQLValue(username),
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"))

	// Temporary debug logging for JQL and effective date range
	s.logger.Debug("GetUserWorklogs JQL",
		"username", username,
		"start", startDate.Format(time.RFC3339),
		"end", endDate.Format(time.RFC3339),
		"jql", jql)

	fields := []string{"summary", "status", "worklog"}
	maxResults := s.config.Jira.MaxResults

	issues, err := s.SearchIssues(ctx, jql, fields, maxResults, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to search issues with worklogs: %w", err)
	}

	s.logger.Debug("Found issues with worklogs", "count", len(issues))

	var worklogRecords []models.WorklogUpdateRecord

	for _, issue := range issues {
		if jiraIssue, ok := issue.(jira.Issue); ok {
			s.logger.Debug("Processing issue", "key", jiraIssue.Key)
			if jiraIssue.Fields.Worklog != nil {
				s.logger.Debug("Worklogs found for issue", "key", jiraIssue.Key, "count", len(jiraIssue.Fields.Worklog.Worklogs))
				for _, worklog := range jiraIssue.Fields.Worklog.Worklogs {
					s.logger.Debug("Checking worklog", "author", worklog.Author.EmailAddress, "started", time.Time(*worklog.Started))

					emailMatch := strings.EqualFold(worklog.Author.EmailAddress, username)

					worklogStarted := time.Time(*worklog.Started)
					startDateMatch := worklogStarted.After(startDate)
					endDateMatch := worklogStarted.Before(endDate.AddDate(0, 0, 1))

					s.logger.Debug("Filter check", "emailMatch", emailMatch, "startDateMatch", startDateMatch, "endDateMatch", endDateMatch)

					if emailMatch && startDateMatch && endDateMatch {
						s.logger.Debug("Worklog matched. Appending to records.")
						worklogRecords = append(worklogRecords, models.WorklogUpdateRecord{
							Timestamp: time.Now(),
							Key:       jiraIssue.Key,
							Summary:   jiraIssue.Fields.Summary,
							Status:    jiraIssue.Fields.Status.Name,
							Assignee:  worklog.Author.DisplayName,
							Comment:   worklog.Comment,
							TimeSpent: int64(worklog.TimeSpentSeconds),
							Started:   time.Time(*worklog.Started),
							Source:    "worklog",
						})
					}
				}
			}
		}
	}

	return worklogRecords, nil
}

// GetAllUsersWorklogs retrieves worklog entries for all users within a date range, processing them concurrently.
func (s *jiraService) GetAllUsersWorklogs(ctx context.Context, startDate, endDate time.Time) ([]models.WorklogUpdateRecord, error) {
	var allWorklogs []models.WorklogUpdateRecord
	var wg sync.WaitGroup
	var mu sync.Mutex

	activeUsers := s.config.GetAllActiveUsers()
	s.logger.Debug("Fetching worklogs for all active users", "count", len(activeUsers))

	for _, user := range activeUsers {
		wg.Add(1)
		go func(user config.JiraUser) {
			defer wg.Done()

			userWorklogs, err := s.GetUserWorklogs(ctx, user.Username, startDate, endDate)
			if err != nil {
				s.logger.Warn("Failed to get worklogs for user", "username", user.Username, "error", err)
				return // Continue to next user
			}

			if len(userWorklogs) > 0 {
				mu.Lock()
				allWorklogs = append(allWorklogs, userWorklogs...)
				mu.Unlock()
				s.logger.Debug("Successfully fetched worklogs for user", "username", user.Username, "count", len(userWorklogs))
			}
		}(user)
	}

	wg.Wait()

	s.logger.Debug("Finished fetching all user worklogs", "total_found", len(allWorklogs))
	return allWorklogs, nil
}

// getDateRangeFromPeriod returns start and end dates based on period string
func (s *jiraService) getDateRangeFromPeriod(period string) (time.Time, time.Time) {
	now := time.Now()

	switch period {
	case "today":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 1).Add(-time.Second)
		return start, end
	case "this_week":
		// Start of week (Monday)
		weekday := int(now.Weekday())
		if weekday == 0 { // Sunday
			weekday = 7
		}
		start := time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 7).Add(-time.Second)
		return start, end
	case "this_month":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 1, 0).Add(-time.Second)
		return start, end
	default:
		// Default to today
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 1).Add(-time.Second)
		return start, end
	}
}
