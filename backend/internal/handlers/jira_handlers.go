package handlers

import (
	"net/http"
	"strconv"
	"time"

	"jira-multi-user-api/internal/models"
	"jira-multi-user-api/internal/services"
	"jira-multi-user-api/pkg/logger"

	"encoding/csv"
	"io"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type JiraHandler struct {
	jiraService services.JiraService
	logger      logger.Logger
}

func NewJiraHandler(jiraService services.JiraService, logger logger.Logger) *JiraHandler {
	return &JiraHandler{
		jiraService: jiraService,
		logger:      logger,
	}
}

// GetFeatures retrieves features/epics from Jira
func (h *JiraHandler) GetFeatures(c *gin.Context) {
	var params models.QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	issues, err := h.jiraService.GetFeatures(c.Request.Context(), &params)
	if err != nil {
		h.logger.Error("Failed to get features", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve features",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	total, countErr := h.jiraService.CountFeatures(c.Request.Context(), &params)
	if countErr != nil {
		h.logger.Warn("Failed to count features", "error", countErr)
		total = len(issues)
	}

	response := models.ProgressSummary{
		Total:  total,
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_features",
			QueryExecuted: "features_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}



// GetTeamBacklog retrieves team backlog (now same as team progress)
func (h *JiraHandler) GetTeamBacklog(c *gin.Context) {
	var params models.QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	issues, err := h.jiraService.GetTeamBacklog(c.Request.Context(), &params)
	if err != nil {
		h.logger.Error("Failed to get team backlog", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve team backlog",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	response := models.ProgressSummary{
		Total:  len(issues),
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_team_backlog",
			QueryExecuted: "team_backlog_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetTeamBacklogGrouped retrieves team backlog grouped by users
func (h *JiraHandler) GetTeamBacklogGrouped(c *gin.Context) {
	var params models.QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	response, err := h.jiraService.GetTeamBacklogGrouped(c.Request.Context(), &params)
	if err != nil {
		h.logger.Error("Failed to get grouped team backlog", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve grouped team backlog",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetUserBacklog retrieves a specific user's backlog
func (h *JiraHandler) GetUserBacklog(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Username is required",
			Message:   "Username parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	issues, err := h.jiraService.GetUserBacklog(c.Request.Context(), username, &filters)
	if err != nil {
		h.logger.Error("Failed to get user backlog", "username", username, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve user backlog",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	response := models.ProgressSummary{
		Total:  len(issues),
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_user_backlog",
			QueryExecuted: "user_backlog_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetUserActivity retrieves a specific user's activity
func (h *JiraHandler) GetUserActivity(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Username is required",
			Message:   "Username parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	// Set default activity days if not specified
	if filters.ActivityDays == 0 {
		filters.ActivityDays = 7
	}

	issues, err := h.jiraService.GetUserActivity(c.Request.Context(), username, &filters)
	if err != nil {
		h.logger.Error("Failed to get user activity", "username", username, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve user activity",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	response := models.ProgressSummary{
		Total:  len(issues),
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_user_activity",
			QueryExecuted: "user_activity_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetUserWorklogAnalysis retrieves comprehensive worklog analysis for a user
func (h *JiraHandler) GetUserWorklogAnalysis(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Username is required",
			Message:   "Username parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	// Set default activity days if not specified
	if filters.ActivityDays == 0 {
		filters.ActivityDays = 30
	}

	response, err := h.jiraService.GetUserWorklogAnalysis(c.Request.Context(), username, &filters)
	if err != nil {
		h.logger.Error("Failed to get user worklog analysis", "username", username, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve user worklog analysis",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}



// GetMultiUserBacklogs retrieves backlogs for multiple users
func (h *JiraHandler) GetMultiUserBacklogs(c *gin.Context) {
	var params models.QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	issues, err := h.jiraService.GetMultiUserBacklogs(c.Request.Context(), &params)
	if err != nil {
		h.logger.Error("Failed to get multi-user backlogs", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve multi-user backlogs",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	response := models.ProgressSummary{
		Total:  len(issues),
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_multi_user_backlogs",
			QueryExecuted: "multi_user_backlogs_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetIssueWorklog retrieves worklog for a specific issue
func (h *JiraHandler) GetIssueWorklog(c *gin.Context) {
	issueKey := c.Param("issueKey")
	if issueKey == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Issue key is required",
			Message:   "Issue key parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	worklog, err := h.jiraService.GetIssueWorklog(c.Request.Context(), issueKey)
	if err != nil {
		h.logger.Error("Failed to get issue worklog", "issueKey", issueKey, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve issue worklog",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, worklog)
}

// GetUserTimeAnalysis retrieves time analysis for a specific user
func (h *JiraHandler) GetUserTimeAnalysis(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Username is required",
			Message:   "Username parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	// Set default activity days if not specified
	if filters.ActivityDays == 0 {
		filters.ActivityDays = 30
	}

	analysis, err := h.jiraService.GetUserTimeAnalysis(c.Request.Context(), username, &filters)
	if err != nil {
		h.logger.Error("Failed to get user time analysis", "username", username, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve user time analysis",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, analysis)
}

// GetWorklogBreakdown retrieves worklog breakdown for a specific user
func (h *JiraHandler) GetWorklogBreakdown(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Username is required",
			Message:   "Username parameter is missing",
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 30
	}

	worklog, err := h.jiraService.CalculateWorklogBreakdown(c.Request.Context(), username, days)
	if err != nil {
		h.logger.Error("Failed to get worklog breakdown", "username", username, "days", days, "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve worklog breakdown",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, worklog)
}

// GetAllUsersProgress retrieves progress for all users
func (h *JiraHandler) GetAllUsersProgress(c *gin.Context) {
	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		h.logger.Error("Failed to bind filter parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid filter parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}

	issues, err := h.jiraService.GetAllUsersProgress(c.Request.Context(), &filters)
	if err != nil {
		h.logger.Error("Failed to get all users progress", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to retrieve all users progress",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	response := models.ProgressSummary{
		Total:  len(issues),
		Issues: issues,
		Metadata: models.ProgressMetadata{
			LastUpdated:   time.Now(),
			DataSource:    "jira_all_users_progress",
			QueryExecuted: "all_users_progress_query",
			ResultCount:   len(issues),
		},
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck provides a simple health check endpoint
func (h *JiraHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now(),
		"service":   "jira-multi-user-api",
	})
}

// DebugJiraFields provides debugging information about available Jira fields
func (h *JiraHandler) DebugJiraFields(c *gin.Context) {
	// This endpoint can be used to debug available Jira fields
	c.JSON(http.StatusOK, gin.H{
		"message":     "Jira fields debug endpoint",
		"timestamp":   time.Now(),
		"browse_base": h.jiraService.GetJiraBrowseBaseURL(),
		"available_fields": []string{
			"summary", "status", "priority", "issuetype", "assignee",
			"created", "updated", "labels", "components", "progress",
			"duedate", "customfield_10016", "project", "storypoints",
		},
	})
}

// GetTarget returns features and backlog items grouped by target category based on target_end
// Rules:
// - today: target_end is empty OR target_end is today
// - this_week: target_end falls within the current week
// - this_month: target_end falls within the current month
// - other: anything else
func (h *JiraHandler) GetTarget(c *gin.Context) {
	var params models.QueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		h.logger.Error("Failed to bind query parameters", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid query parameters",
			Message:   err.Error(),
			Code:      http.StatusBadRequest,
			Timestamp: time.Now(),
		})
		return
	}
    ctx := c.Request.Context()
    features, _ := h.jiraService.GetFeatures(ctx, &params)
    backlog, _ := h.jiraService.GetTeamBacklog(ctx, &params)
    grouped := func(items []models.EnhancedIssue) map[string][]models.EnhancedIssue {
		res := map[string][]models.EnhancedIssue{"today": {}, "this_week": {}, "this_month": {}, "other": {}}
		now := time.Now()
		startOfWeek := now.AddDate(0, 0, -int(now.Weekday()))
		endOfWeek := startOfWeek.AddDate(0, 0, 7)
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		endOfMonth := startOfMonth.AddDate(0, 1, 0)
        isToday := func(t time.Time) bool { return t.Year() == now.Year() && t.YearDay() == now.YearDay() }
        isThisWeek := func(t time.Time) bool { return t.After(startOfWeek) && t.Before(endOfWeek) }
        isThisMonth := func(t time.Time) bool { return t.After(startOfMonth) && t.Before(endOfMonth) }
        for _, it := range items {
            var targetStart, targetEnd *time.Time
            if it.CustomFields != nil {
                // Accept either time.Time or string values in custom fields
                parseToTimePtr := func(val interface{}) *time.Time {
                    switch vv := val.(type) {
                    case time.Time:
                        v := vv
                        return &v
                    case *time.Time:
                        return vv
                    case string:
                        // Try RFC3339, then fallback to yyyy-mm-dd
                        if parsed, err := time.Parse(time.RFC3339, vv); err == nil {
                            return &parsed
                        }
                        if parsed, err := time.Parse("2006-01-02", vv); err == nil {
                            return &parsed
                        }
                    }
                    return nil
                }
                if v, ok := it.CustomFields["target_start"]; ok {
                    targetStart = parseToTimePtr(v)
                }
                if v, ok := it.CustomFields["target_end"]; ok {
                    targetEnd = parseToTimePtr(v)
                }
            }

            matched := false
            // Today: target_start is today OR target_end is today
            if targetStart != nil && isToday(*targetStart) {
                res["today"] = append(res["today"], it)
                matched = true
            }
            if targetEnd != nil && isToday(*targetEnd) {
                res["today"] = append(res["today"], it)
                matched = true
            }

            // Week/Month based on target_end only (can overlap with today)
            if targetEnd != nil && isThisWeek(*targetEnd) {
                res["this_week"] = append(res["this_week"], it)
                matched = true
            }
            if targetEnd != nil && isThisMonth(*targetEnd) {
                res["this_month"] = append(res["this_month"], it)
                matched = true
            }

            if !matched {
                res["other"] = append(res["other"], it)
            }
        }
		return res
	}
	c.JSON(http.StatusOK, gin.H{
        "features": grouped(features),
        "backlog":  grouped(backlog),
	})
}

// StoreTargetSnapshot stores a snapshot of the current target grouping (features and backlog) as a CSV file
func (h *JiraHandler) StoreTargetSnapshot(c *gin.Context) {
	type SnapshotRequest struct {
		Type     string                   `json:"type" binding:"required"` // today, this_week, this_month
		Date     string                   `json:"date" binding:"required"` // YYYY-MM-DD
		Features []map[string]interface{} `json:"features"`
		Backlog  []map[string]interface{} `json:"backlog"`
	}
	var req SnapshotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "message": err.Error()})
		return
	}

	// Validate that we have data to save
	if len(req.Features) == 0 && len(req.Backlog) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No data to save", "message": "Both features and backlog arrays are empty"})
		return
	}

	// Validate date format
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format", "message": "Date must be in YYYY-MM-DD format"})
		return
	}

    dir := filepath.Join("data", "target_snapshots")
	_ = os.MkdirAll(dir, 0o755)
	filename := filepath.Join(dir, req.Type+"_"+req.Date+".csv")
	f, err := os.Create(filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create snapshot file"})
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	headers := []string{"source", "key", "summary", "status", "priority", "issue_type", "assignee", "target_start", "target_end", "progress_percent"}
	_ = w.Write(headers)
	writeRows := func(source string, items []map[string]interface{}) {
		for _, it := range items {
			row := []string{source}
			row = append(row,
				toString(it["key"]),
				toString(it["summary"]),
				toString(it["status"]),
				toString(it["priority"]),
				toString(it["issue_type"]),
				toString(it["assignee"]),
				toString(it["target_start"]),
				toString(it["target_end"]),
				toString(it["progress_percent"]),
			)
			_ = w.Write(row)
		}
	}
	writeRows("features", req.Features)
	writeRows("backlog", req.Backlog)
	w.Flush()
    c.JSON(http.StatusOK, gin.H{"status": "snapshot stored", "file": filename})
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case int:
		return strconv.Itoa(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return ""
	}
}

// ListTargetSnapshots lists available target snapshot files
func (h *JiraHandler) ListTargetSnapshots(c *gin.Context) {
    dir := filepath.Join("data", "target_snapshots")
	files, err := os.ReadDir(dir)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"snapshots": []string{}})
		return
	}
	var snapshots []string
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".csv" {
			snapshots = append(snapshots, f.Name())
		}
	}
	c.JSON(http.StatusOK, gin.H{"snapshots": snapshots})
}

// GetTargetSnapshot retrieves a specific target snapshot CSV file
func (h *JiraHandler) GetTargetSnapshot(c *gin.Context) {
	typeStr := c.Param("type")
	dateStr := c.Param("date")
    filename := filepath.Join("data", "target_snapshots", typeStr+"_"+dateStr+".csv")
	f, err := os.Open(filename)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Snapshot not found"})
		return
	}
	defer f.Close()
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename="+typeStr+"_"+dateStr+".csv")
	_, _ = io.Copy(c.Writer, f)
}
