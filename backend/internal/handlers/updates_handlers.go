package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"jira-multi-user-api/internal/models"
	"jira-multi-user-api/internal/services"
	"jira-multi-user-api/pkg/logger"

	"github.com/gin-gonic/gin"
)

type UpdatesHandler struct {
	svc     services.UpdatesService
	jiraSvc services.JiraService
	logger  logger.Logger
}

func NewUpdatesHandler(svc services.UpdatesService, jiraSvc services.JiraService, logger logger.Logger) *UpdatesHandler {
	return &UpdatesHandler{svc: svc, jiraSvc: jiraSvc, logger: logger}
}

type createUpdateRequest struct {
	Source       string  `json:"source" binding:"required"`
	Key          string  `json:"key" binding:"required"`
	Summary      string  `json:"summary"`
	Status       string  `json:"status"`
	Priority     string  `json:"priority"`
	IssueType    string  `json:"issue_type"`	
	Assignee     string  `json:"assignee"`
	Due          *string `json:"due"`
	Created      *string `json:"created"`
	ProgressPerc *int    `json:"progress_percent"`
	Comment      string  `json:"comment" binding:"required"`
}

func (h *UpdatesHandler) CreateUpdate(c *gin.Context) {
	var req createUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid request", Message: err.Error(), Code: http.StatusBadRequest, Timestamp: time.Now()})
		return
	}

	// Map createUpdateRequest to models.UpdateRecord
	updateRecord := models.UpdateRecord{
		Timestamp:      time.Now(), // Use current time for the update
		Source:         req.Source,
		Key:            req.Key,
		Summary:        req.Summary,
		Status:         req.Status,
		Priority:       req.Priority,
		IssueType:      req.IssueType,
		Assignee:       req.Assignee,
		Comment:        req.Comment,
	}
	// Parse and assign pointer fields if they exist
	if req.Due != nil && *req.Due != "" {
		if t, err := time.Parse("2006-01-02", *req.Due); err == nil {
			updateRecord.Due = &t
		} else {
			h.logger.Warn("Failed to parse Due date", "value", *req.Due, "error", err)
		}
	}
	if req.Created != nil && *req.Created != "" {
		if t, err := time.Parse("2006-01-02", *req.Created); err == nil {
			updateRecord.Created = &t
		} else {
			h.logger.Warn("Failed to parse Created date", "value", *req.Created, "error", err)
		}
	}
	if req.ProgressPerc != nil {
		updateRecord.ProgressPct = req.ProgressPerc
	}

	// Call the new service method to create the manual update
	if err := h.svc.CreateManualUpdate(updateRecord); err != nil {
		h.logger.Error("Failed to create manual update", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Failed to create manual update",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "success", "message": "Update created successfully"})
}

func (h *UpdatesHandler) ListUpdates(c *gin.Context) {
	period := c.DefaultQuery("period", "")
	var startPtr, endPtr *time.Time
	startStr := c.Query("start")
	endStr := c.Query("end")
	if startStr != "" && endStr != "" {
		if s, err := time.Parse("2006-01-02", startStr); err == nil {
			if e, err2 := time.Parse("2006-01-02", endStr); err2 == nil {
				startPtr = &s
				// end is inclusive of the whole day
				e2 := e.AddDate(0, 0, 1)
				endPtr = &e2
			}
		}
	}
	updates, err := h.svc.List(period, startPtr, endPtr)
	if err != nil {
		h.logger.Error("failed to list updates", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to list updates", Message: err.Error(), Code: http.StatusInternalServerError, Timestamp: time.Now()})
		return
	}

	// Optional filters: source, assignee, key (contains)
	source := c.Query("source")
	assignee := c.Query("assignee")
	key := c.Query("key")

	// Apply filters
	if source != "" {
		updates = h.filterUpdatesBySource(updates, source)
	}
	if assignee != "" {
		updates = h.filterUpdatesByAssignee(updates, assignee)
	}
	if key != "" {
		updates = h.filterUpdatesByKey(updates, key)
	}

	c.JSON(http.StatusOK, gin.H{
		"updates": updates,
		"total":   len(updates),
		"period":  period,
	})
}

// GetWorklogUpdates retrieves worklog entries from JIRA and returns them as updates
func (h *UpdatesHandler) GetWorklogUpdates(c *gin.Context) {
	// Parse query parameters
	username := c.Query("username")
	period := c.DefaultQuery("period", "today")
	maxResults := 100 // Default max results

	// Parse max results if provided
	if maxResultsStr := c.Query("max_results"); maxResultsStr != "" {
		if parsed, err := strconv.Atoi(maxResultsStr); err == nil && parsed > 0 {
			maxResults = parsed
		}
	}

	// Create worklog query parameters
	params := &models.WorklogQueryParams{
		Username:   username,
		Period:     period,
		MaxResults: maxResults,
	}

	// Get worklog updates from JIRA
	worklogResponse, err := h.jiraSvc.GetWorklogUpdates(c.Request.Context(), params)
	if err != nil {
		h.logger.Error("failed to retrieve worklog updates", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "failed to retrieve worklog updates",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	// Process and save all worklogs
	if err := h.svc.ProcessAndSaveWorklogs(worklogResponse.Worklogs); err != nil {
		h.logger.Error("failed to process and save worklog updates", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "failed to process and save worklog updates",
			Message:   err.Error(),
			Code:      http.StatusInternalServerError,
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":         "success",
		"message":        "Worklog updates retrieved and processed",
		"worklogs_found": func() int { if worklogResponse.Total > 0 { return worklogResponse.Total } else { return 0 } }(),
		"period":         period,
		"username":       username,
	})
}

// helper methods for filtering updates
func (h *UpdatesHandler) filterUpdatesBySource(updates []models.UpdateRecord, source string) []models.UpdateRecord {
	var filtered []models.UpdateRecord
	for _, update := range updates {
		if strings.ToLower(update.Source) == strings.ToLower(source) {
			filtered = append(filtered, update)
		}
	}
	return filtered
}

func (h *UpdatesHandler) filterUpdatesByAssignee(updates []models.UpdateRecord, assignee string) []models.UpdateRecord {
	var filtered []models.UpdateRecord
	for _, update := range updates {
		if strings.Contains(strings.ToLower(update.Assignee), strings.ToLower(assignee)) {
			filtered = append(filtered, update)
		}
	}
	return filtered
}

func (h *UpdatesHandler) filterUpdatesByKey(updates []models.UpdateRecord, key string) []models.UpdateRecord {
	var filtered []models.UpdateRecord
	for _, update := range updates {
		if strings.Contains(strings.ToLower(update.Key), strings.ToLower(key)) {
			filtered = append(filtered, update)
		}
	}
	return filtered
}