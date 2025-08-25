package models

import (
	"time"
)

// API Response structures
type APIResponse struct {
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Message   string      `json:"message,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

type ProgressSummary struct {
	Total    int              `json:"total"`
	Issues   []EnhancedIssue  `json:"issues"`
	Metadata ProgressMetadata `json:"metadata"`
}

type ProgressMetadata struct {
	LastUpdated   time.Time `json:"last_updated"`
	DataSource    string    `json:"data_source"`
	QueryExecuted string    `json:"query_executed"`
	ResultCount   int       `json:"result_count"`
}

type EnhancedIssue struct {
	Key          string                 `json:"key"`
	Summary      string                 `json:"summary"`
	Description  string                 `json:"description,omitempty"`
	Status       string                 `json:"status"`
	Priority     string                 `json:"priority"`
	IssueType    string                 `json:"issue_type"`
	Project      string                 `json:"project"`
	Assignee     *UserInfo              `json:"assignee,omitempty"`
	Created      time.Time              `json:"created"`
	Updated      time.Time              `json:"updated"`
	Due          *time.Time             `json:"due,omitempty"`
	StoryPoints  float64                `json:"story_points,omitempty"`
	Labels       []string               `json:"labels,omitempty"`
	Components   []string               `json:"components,omitempty"`
	Progress     *ProgressInfo          `json:"progress,omitempty"`
	Worklog      *WorklogSummary        `json:"worklog,omitempty"`
	CustomFields map[string]interface{} `json:"custom_fields,omitempty"`
}

type ProgressInfo struct {
	Percent  int `json:"percent"`
	Total    int `json:"total"`
	Progress int `json:"progress"`
}

type WorklogSummary struct {
	TotalTimeSpent  int64                  `json:"total_time_spent"` // in seconds
	TotalTimeSpentHours float64 `json:"total_time_spent_hours"` // in hours
	WorklogEntries  []WorklogEntry         `json:"worklog_entries"`
	DailyBreakdown  map[string]WorklogDay  `json:"daily_breakdown"`
	WeeklyBreakdown map[string]WorklogWeek `json:"weekly_breakdown"`
}

type WorklogEntry struct {
	Author    string    `json:"author"`
	TimeSpent int64     `json:"time_spent"` // in seconds
	Comment   string    `json:"comment"`
	Started   time.Time `json:"started"`
	Updated   time.Time `json:"updated"`
}

type WorklogDay struct {
	Date      string   `json:"date"`
	TimeSpent int64    `json:"time_spent"` // in seconds
	TimeSpentHours float64 `json:"time_spent_hours"` // in hours
	Issues    []string `json:"issues"`
}

type WorklogWeek struct {
	WeekStart      string                `json:"week_start"`
	WeekEnd        string                `json:"week_end"`
	TimeSpent      int64                 `json:"time_spent"` // in seconds
	TimeSpentHours float64 `json:"time_spent_hours"` // in hours
	Issues         []string              `json:"issues"`
	DailyBreakdown map[string]WorklogDay `json:"daily_breakdown"`
}

type UserBacklogResponse struct {
	User     UserInfo        `json:"user"`
	Backlog  ProgressSummary `json:"backlog"`
	Activity ProgressSummary `json:"activity"`
}

type MultiUserResponse struct {
	Users     []UserBacklogResponse `json:"users"`
	Total     int                   `json:"total"`
	Generated time.Time             `json:"generated"`
}

type TeamBacklogResponse struct {
	Users     []UserBacklogSummary `json:"users"`
	Total     int                  `json:"total"`
	Generated time.Time            `json:"generated"`
	Metadata  ProgressMetadata     `json:"metadata"`
}

type UserBacklogSummary struct {
	User         UserInfo        `json:"user"`
	BacklogItems []EnhancedIssue `json:"backlog_items"`
	ActiveItems  []EnhancedIssue `json:"active_items"`
	TotalBacklog int             `json:"total_backlog"`
	TotalActive  int             `json:"total_active"`
	Status       string          `json:"status"` // Overall status summary
}

type UserActivityResponse struct {
	User         UserInfo        `json:"user"`
	Activity     ProgressSummary `json:"activity"`
	Worklog      WorklogSummary  `json:"worklog"`
	TimeAnalysis TimeAnalysis    `json:"time_analysis"`
}

type TimeAnalysis struct {
	Today     WorklogDay   `json:"today"`
	ThisWeek  WorklogWeek  `json:"this_week"`
	LastWeek  WorklogWeek  `json:"last_week"`
	ThisMonth WorklogMonth `json:"this_month"`
}

type WorklogMonth struct {
	Month           string                 `json:"month"`
	TimeSpent       int64                  `json:"time_spent"` // in seconds
	Issues          []string               `json:"issues"`
	WeeklyBreakdown map[string]WorklogWeek `json:"weekly_breakdown"`
}

// New models for worklog updates
type WorklogUpdateRecord struct {
	Timestamp time.Time `json:"timestamp"`
	Key       string    `json:"key"`
	Summary   string    `json:"summary"`
	Status    string    `json:"status"`
	Assignee  string    `json:"assignee"`   // worklog author
	Comment   string    `json:"comment"`    // worklog comment
	TimeSpent int64     `json:"time_spent"` // in seconds
	Started   time.Time `json:"started"`
	Source    string    `json:"source"` // "worklog"
}

type WorklogQueryParams struct {
	Username   string    `form:"username" json:"username"`     // Single user or empty for all users
	StartDate  time.Time `form:"start_date" json:"start_date"` // Start date for worklog search
	EndDate    time.Time `form:"end_date" json:"end_date"`     // End date for worklog search
	Period     string    `form:"period" json:"period"`         // "today", "this_week", "this_month"
	MaxResults int       `form:"max_results" json:"max_results"`
}

type WorklogResponse struct {
	Worklogs  []WorklogUpdateRecord `json:"worklogs"`
	Total     int                   `json:"total"`
	Period    string                `json:"period"`
	Generated time.Time             `json:"generated"`
}

type UserInfo struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Team        string `json:"team"`
	Active      bool   `json:"active"`
}

// Request/Query Parameters
type QueryParams struct {
	Username       string `form:"username" json:"username"`
	Usernames      string `form:"usernames" json:"usernames"` // Comma-separated
	Team           string `form:"team" json:"team"`
	Role           string `form:"role" json:"role"`
	Status         string `form:"status" json:"status"`
	Priority       string `form:"priority" json:"priority"`
	IssueType      string `form:"issuetype" json:"issuetype"`
	Project        string `form:"project" json:"project"`
	ActivityDays   int    `form:"activity_days" json:"activity_days"`
	MaxResults     int    `form:"max_results" json:"max_results"`
	StartAt        int    `form:"start_at" json:"start_at"`
	SortBy         string `form:"sort_by" json:"sort_by"`
	SortOrder      string `form:"sort_order" json:"sort_order"`
	IncludeWorklog bool   `form:"include_worklog" json:"include_worklog"`
}

type FilterOptions struct {
	Status         string     `json:"status,omitempty"`
	Priority       string     `json:"priority,omitempty"`
	IssueType      string     `json:"issue_type,omitempty"`
	Project        string     `json:"project,omitempty"`
	ActivityDays   int        `json:"activity_days,omitempty"`
	DateRange      *DateRange `json:"date_range,omitempty"`
	Labels         []string   `json:"labels,omitempty"`
	Components     []string   `json:"components,omitempty"`
	IncludeWorklog bool       `json:"include_worklog,omitempty"`
}

type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type SystemStatus struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Version   string            `json:"version"`
	Services  map[string]string `json:"services"`
}

type ErrorResponse struct {
	Error     string    `json:"error"`
	Message   string    `json:"message"`
	Code      int       `json:"code"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"request_id,omitempty"`
}

// UpdateRecord represents a manual status update for an issue stored in CSV
type UpdateRecord struct {
	Timestamp   time.Time  `json:"timestamp"`
	Source      string     `json:"source"` // features or team_backlog
	Key         string     `json:"key"`
	Summary     string     `json:"summary"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	IssueType   string     `json:"issue_type"`
	Assignee    string     `json:"assignee"`
	Due         *time.Time `json:"due,omitempty"`
	Created     *time.Time `json:"created,omitempty"`
	ProgressPct *int       `json:"progress_percent,omitempty"`
	TimeSpent   int64      `json:"time_spent,omitempty"` // Added back
	Comment     string     `json:"comment"`
}