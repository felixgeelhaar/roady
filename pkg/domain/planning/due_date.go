package planning

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// DueDate preserves the supplied calendar date or RFC3339 timestamp and offset.
type DueDate string

const (
	DueUpcoming = "upcoming"
	DueOverdue  = "overdue"
)

// RFC3339 requires a two-digit hour and a valid numeric timezone offset.
var dueTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`)

// ParseDueDate accepts an empty value to clear the deadline.
func ParseDueDate(value string) (DueDate, error) {
	due := DueDate(strings.TrimSpace(value))
	if _, ok := due.Deadline(time.UTC); due != "" && !ok {
		return "", fmt.Errorf("invalid due_date %q: use YYYY-MM-DD or an RFC3339 timestamp with timezone", value)
	}
	return due, nil
}

// Deadline interprets a calendar date as the start of the next day in loc.
// Using the next midnight also handles days that are shorter or longer than 24 hours.
func (d DueDate) Deadline(loc *time.Location) (time.Time, bool) {
	switch {
	case len(d) == len(time.DateOnly):
		day, err := time.Parse(time.DateOnly, string(d))
		if err == nil {
			return time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, loc), true
		}
	case dueTimestamp.MatchString(string(d)):
		at, err := time.Parse(time.RFC3339, string(d))
		return at, err == nil
	}
	return time.Time{}, false
}

// Status classifies deadlines for unfinished tasks at the supplied local time.
func (d DueDate) Status(now time.Time, status TaskStatus) string {
	deadline, ok := d.Deadline(now.Location())
	if !ok || status.IsComplete() {
		return ""
	}
	if now.Before(deadline) {
		return DueUpcoming
	}
	return DueOverdue
}

// Label formats a deadline for text output.
func (d DueDate) Label(status string) string {
	if d == "" {
		return ""
	}
	if status == "" {
		return "due " + string(d)
	}
	return fmt.Sprintf("due %s (%s)", d, status)
}

// ValidateDueFilter checks the filter shared by CLI and MCP task listings.
func ValidateDueFilter(filter string) error {
	switch filter {
	case "", DueUpcoming, DueOverdue:
		return nil
	default:
		return fmt.Errorf("unknown deadline filter %q: use upcoming or overdue", filter)
	}
}
