package services

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"jira-multi-user-api/internal/models"
	"jira-multi-user-api/pkg/logger"
)

// formatTimeSpent converts seconds to a human-readable string (e.g., "1h 30m").
func formatTimeSpent(seconds int64) string {
	if seconds <= 0 {
		return "0m"
	}

	hours := seconds / 3600
	minutes := (seconds % 3600) / 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm", minutes)
	}
	return "0m"
}

// parseTimeSpent converts a human-readable time string (e.g., "1h 30m") to seconds.
func parseTimeSpent(timeStr string) (int64, error) {
	timeStr = strings.TrimSpace(timeStr)
	var totalSeconds int64

	re := regexp.MustCompile(`(?:(\d+)h)?(?:\s*(\d+)m)?`)
	matches := re.FindStringSubmatch(timeStr)

	if len(matches) > 1 && matches[1] != "" {
		hours, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			return 0, err
		}
		totalSeconds += hours * 3600
	}

	if len(matches) > 2 && matches[2] != "" {
		minutes, err := strconv.ParseInt(matches[2], 10, 64)
		if err != nil {
			return 0, err
		}
		totalSeconds += minutes * 60
	}

	return totalSeconds, nil
}

type UpdatesService interface {
	List(period string, start, end *time.Time) ([]models.UpdateRecord, error)
	ProcessAndSaveWorklogs(worklogs []models.WorklogUpdateRecord) error
	CreateManualUpdate(update models.UpdateRecord) error
}

type csvUpdatesService struct {
	baseDir string // directory where per-source weekly CSVs are stored
	logger  logger.Logger
}

func NewCSVUpdatesService(path string, logger logger.Logger) UpdatesService {
	if path == "" {
		path = filepath.Join("data", "updates")
	}
	_ = os.MkdirAll(path, 0o755)
	return &csvUpdatesService{baseDir: path, logger: logger}
}

// build weekly file path: data/updates/<source>/<YYYY>-W<ww>.csv
func (s *csvUpdatesService) weeklyFile(ts time.Time, source string) string {
	if source == "" {
		source = "misc"
	}
	source = strings.ToLower(strings.ReplaceAll(source, " ", "_"))
	year, week := ts.ISOWeek()
	dir := filepath.Join(s.baseDir, source)
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, fmt.Sprintf("%d-W%02d.csv", year, week))
}

func (s *csvUpdatesService) ProcessAndSaveWorklogs(worklogs []models.WorklogUpdateRecord) error {
	if len(worklogs) == 0 {
		return nil // Nothing to process
	}

	// Group worklogs by week to process each CSV file separately
	worklogsByWeek := make(map[string][]models.WorklogUpdateRecord)
	for _, wl := range worklogs {
		year, week := wl.Started.ISOWeek()
		weekKey := fmt.Sprintf("%d-W%02d", year, week)
		worklogsByWeek[weekKey] = append(worklogsByWeek[weekKey], wl)
	}

	for weekKey, weeklyWorklogs := range worklogsByWeek {
		// Determine the path for the weekly CSV file
		// Use the first worklog\'s timestamp to determine the file path
		filePath := s.weeklyFile(weeklyWorklogs[0].Started, weeklyWorklogs[0].Source)

		// Aggregate worklogs for the current week
		aggregatedRecords := make(map[string]models.UpdateRecord)
		for _, wl := range weeklyWorklogs {
			// Key for aggregation: IssueKey + Date
			key := wl.Key + "_" + wl.Started.Format("2006-01-02")

			if existing, ok := aggregatedRecords[key]; ok {
				existing.TimeSpent += wl.TimeSpent // Aggregate TimeSpent
				aggregatedRecords[key] = existing
			} else {
				aggregatedRecords[key] = models.UpdateRecord{
					Timestamp: wl.Started, // Use worklog start time as the record timestamp
					Source:    wl.Source,
					Key:       wl.Key,
					Summary:   wl.Summary,
					Status:    wl.Status,
					Assignee:  wl.Assignee,
					Comment:   wl.Comment,
					TimeSpent: wl.TimeSpent, // Add TimeSpent back
				}
			}
		}

		// Convert map to slice for writing
		var recordsToWrite []models.UpdateRecord
		for _, rec := range aggregatedRecords {
			recordsToWrite = append(recordsToWrite, rec)
		}

		// Write aggregated records to CSV, overwriting existing file
		header := []string{"timestamp", "source", "key", "summary", "status", "priority", "issue_type", "assignee", "due", "created", "progress_percent", "time_spent", "comment"}
		if err := s.writeRecords(filePath, header, recordsToWrite); err != nil {
			return fmt.Errorf("failed to write aggregated worklogs for week %s: %w", weekKey, err)
		}
	}

	return nil
}

func (s *csvUpdatesService) CreateManualUpdate(update models.UpdateRecord) error {
	// Ensure the source is set to "manual" for consistency
	update.Source = "manual"
	// Use current time for timestamp if not provided (though it should be from handler)
	if update.Timestamp.IsZero() {
		update.Timestamp = time.Now()
	}

	filePath := s.weeklyFile(update.Timestamp, update.Source)

	// Define the full header for all UpdateRecord fields
	header := []string{
		"timestamp", "source", "key", "summary", "status", "priority", "issue_type",
		"assignee", "due", "created", "progress_percent", "time_spent", "comment",
	}

	// Read existing records
	existingRecordsMap, err := s.readRecords(filePath, header)
	if err != nil {
		return fmt.Errorf("failed to read existing manual updates: %w", err)
	}

	// Convert map to slice for writing
	var recordsToWrite []models.UpdateRecord
	for _, rec := range existingRecordsMap {
		recordsToWrite = append(recordsToWrite, rec)
	}
	recordsToWrite = append(recordsToWrite, update) // Append the new update

	// Sort records by timestamp for consistent CSV output (optional but good practice)
	sort.Slice(recordsToWrite, func(i, j int) bool {
		return recordsToWrite[i].Timestamp.Before(recordsToWrite[j].Timestamp)
	})

	// Write all records back to CSV, overwriting existing file
	if err := s.writeRecords(filePath, header, recordsToWrite); err != nil {
		return fmt.Errorf("failed to write manual update to CSV: %w", err)
	}

	return nil
}

func (s *csvUpdatesService) readRecords(path string, header []string) (map[string]models.UpdateRecord, error) {
	records := make(map[string]models.UpdateRecord)
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)

	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return records, nil
	}

	headerMap := make(map[string]int)
	for i, h := range rows[0] {
		headerMap[h] = i
	}

	for _, row := range rows[1:] {
		// Use a combination of timestamp and key as a pseudo-unique identifier for the map
		ts, _ := time.Parse(time.RFC3339, s.getCSVValue(row, headerMap, "timestamp"))
		key := s.getCSVValue(row, headerMap, "key") + "_" + ts.Format("2006-01-02T15:04:05Z07:00") // Use full timestamp for uniqueness

		var pctPtr *int
		if val := s.getCSVValue(row, headerMap, "progress_percent"); val != "" {
			if p, err := strconv.Atoi(val); err == nil {
				pctPtr = &p
			}
		}

		var dueTime *time.Time
		if val := s.getCSVValue(row, headerMap, "due"); val != "" {
			if t, err := time.Parse("2006-01-02", val); err == nil {
				dueTime = &t
			}
		}

		var createdTime *time.Time
		if val := s.getCSVValue(row, headerMap, "created"); val != "" {
			if t, err := time.Parse("2006-01-02", val); err == nil {
				createdTime = &t
			}
		}

		var timeSpent int64
		if val := s.getCSVValue(row, headerMap, "time_spent"); val != "" {
			if ts, err := parseTimeSpent(val); err == nil {
				timeSpent = ts
			}
		}

		records[key] = models.UpdateRecord{
			Timestamp:   ts,
			Source:      s.getCSVValue(row, headerMap, "source"),
			Key:         s.getCSVValue(row, headerMap, "key"),
			Summary:     s.getCSVValue(row, headerMap, "summary"),
			Status:      s.getCSVValue(row, headerMap, "status"),
			Priority:    s.getCSVValue(row, headerMap, "priority"),
			IssueType:   s.getCSVValue(row, headerMap, "issue_type"),
			Assignee:    s.getCSVValue(row, headerMap, "assignee"),
			Due:         dueTime,
			Created:     createdTime,
			ProgressPct: pctPtr,
			TimeSpent:   timeSpent,
			Comment:     s.getCSVValue(row, headerMap, "comment"),
		}
	}

	return records, nil
}

func (s *csvUpdatesService) writeRecords(path string, header []string, records []models.UpdateRecord) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write(header); err != nil {
		return err
	}

	for _, record := range records {
		// Convert pointers to string for CSV writing
		dueStr := ""
		if record.Due != nil {
			dueStr = record.Due.Format("2006-01-02")
		}
		createdStr := ""
		if record.Created != nil {
			createdStr = record.Created.Format("2006-01-02")
		}
		progressPctStr := ""
		if record.ProgressPct != nil {
			progressPctStr = strconv.Itoa(*record.ProgressPct)
		}

		row := []string{
			record.Timestamp.Format(time.RFC3339),
			record.Source,
			record.Key,
			record.Summary,
			record.Status,
			record.Priority,
			record.IssueType,
			record.Assignee,
			dueStr,
			createdStr,
			progressPctStr,
			formatTimeSpent(record.TimeSpent), // Format TimeSpent back to human-readable
			record.Comment,
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func (s *csvUpdatesService) List(period string, start, end *time.Time) ([]models.UpdateRecord, error) {
	s.logger.Debug("List: Received parameters", "period", period, "start_param", start, "end_param", end)

	// Determine range
	now := time.Now()
	var startRange, endRange time.Time
	if start != nil && end != nil {
		startRange = *start
		endRange = *end
	} else {
		switch period {
		case "daily":
			startRange = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			endRange = startRange.Add(24 * time.Hour)
		case "weekly":
			weekday := int(now.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			startRange = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(weekday - 1))
			endRange = startRange.AddDate(0, 0, 7)
		case "monthly":
			startRange = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			endRange = startRange.AddDate(0, 1, 0)
		}
	}

	s.logger.Debug("List: Calculated date range", "start_range", startRange, "end_range", endRange)

	// Collect CSV files under baseDir
	var files []string
	_ = filepath.WalkDir(s.baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".csv") {
			files = append(files, path)
		}
		return nil
	})

	s.logger.Debug("List: Collected CSV files", "count", len(files), "files", files)

	var updates []models.UpdateRecord
	// Define the full header for all UpdateRecord fields for reading
	// fullHeader := []string{
	// 	"timestamp", "source", "key", "summary", "status", "priority", "issue_type",
	// 	"assignee", "due", "created", "progress_percent", "comment",
	// }

	for _, p := range files {
		s.logger.Debug("List: Reading file", "path", p)
		f, err := os.Open(p)
		if err != nil {
			s.logger.Warn("List: Failed to open file", "path", p, "error", err)
			continue
		}
		r := csv.NewReader(f)

		rows, err := r.ReadAll()
		f.Close()
		if err != nil || len(rows) == 0 {
			s.logger.Warn("List: Failed to read CSV or empty rows", "path", p, "error", err)
			continue
		}
		s.logger.Debug("List: Read CSV rows", "path", p, "row_count", len(rows))

		headerMap := make(map[string]int)
		for i, h := range rows[0] {
			headerMap[h] = i
		}

		for _, row := range rows[1:] {
			// Use getCSVValue for all fields
			ts, _ := time.Parse(time.RFC3339, s.getCSVValue(row, headerMap, "timestamp"))
			if err != nil {
				s.logger.Warn("List: Failed to parse timestamp", "path", p, "timestamp", s.getCSVValue(row, headerMap, "timestamp"), "error", err)
				continue
			}
			s.logger.Debug("List: Processing row timestamp", "timestamp", ts, "start_range", startRange, "end_range", endRange)
			if !startRange.IsZero() && !endRange.IsZero() {
				if ts.Before(startRange) || !ts.Before(endRange) {
					s.logger.Debug("List: Skipping row due to date filter", "timestamp", ts)
					continue
				}
			}

			var pctPtr *int
			if val := s.getCSVValue(row, headerMap, "progress_percent"); val != "" {
				if v, err := strconv.Atoi(val); err == nil {
					pctPtr = &v
				}
			}

			var dueTime *time.Time
			if val := s.getCSVValue(row, headerMap, "due"); val != "" {
				if t, err := time.Parse("2006-01-02", val); err == nil {
					dueTime = &t
				}
			}

			var createdTime *time.Time
			if val := s.getCSVValue(row, headerMap, "created"); val != "" {
				if t, err := time.Parse("2006-01-02", val); err == nil {
					createdTime = &t
				}
			}

			var timeSpent int64
			if val := s.getCSVValue(row, headerMap, "time_spent"); val != "" {
				if ts, err := parseTimeSpent(val); err == nil {
					timeSpent = ts
				}
			}

			updateRecord := models.UpdateRecord{
				Timestamp:   ts,
				Source:      s.getCSVValue(row, headerMap, "source"),
				Key:         s.getCSVValue(row, headerMap, "key"),
				Summary:     s.getCSVValue(row, headerMap, "summary"),
				Status:      s.getCSVValue(row, headerMap, "status"),
				Priority:    s.getCSVValue(row, headerMap, "priority"),
				IssueType:   s.getCSVValue(row, headerMap, "issue_type"),
				Assignee:    s.getCSVValue(row, headerMap, "assignee"),
				Due:         dueTime,
				Created:     createdTime,
				ProgressPct: pctPtr,
				TimeSpent:   timeSpent,
				Comment:     s.getCSVValue(row, headerMap, "comment"),
			}
			updates = append(updates, updateRecord)
			s.logger.Debug("List: Read update record", "source", updateRecord.Source, "key", updateRecord.Key, "time_spent", updateRecord.TimeSpent)
		}
	}
	s.logger.Debug("List: Finished reading updates", "total_updates", len(updates))
	return updates, nil
}

// Helper to safely get value from CSV row by header name
func (s *csvUpdatesService) getCSVValue(row []string, headerMap map[string]int, fieldName string) string {
	if idx, ok := headerMap[fieldName]; ok && idx < len(row) {
		return row[idx]
	}
	return ""
}
