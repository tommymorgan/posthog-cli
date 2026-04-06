package duration

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Parse interprets a duration string as either a relative duration subtracted
// from ref, or an absolute date/datetime. Relative formats: 30m, 24h, 7d, 1w.
// Absolute formats: 2006-01-02, 2006-01-02T15:04:05, 2006-01-02T15:04:05+07:00.
func Parse(s string, ref time.Time) (time.Time, error) {
	if isRelative(s) {
		return parseRelative(s, ref)
	}
	return parseAbsolute(s)
}

// ValidateRange returns an error if since is not before until.
func ValidateRange(since, until time.Time) error {
	if !since.Before(until) {
		return fmt.Errorf("invalid range: since (%s) must be before until (%s)",
			since.Format(time.RFC3339), until.Format(time.RFC3339))
	}
	return nil
}

// isRelative distinguishes "7d" from "2026-04-01" by checking that the string
// starts with a digit and contains no hyphens (dates always contain hyphens).
func isRelative(s string) bool {
	if len(s) < 2 {
		return false
	}
	return unicode.IsDigit(rune(s[0])) && !strings.Contains(s, "-")
}

func parseRelative(s string, ref time.Time) (time.Time, error) {
	unitIdx := strings.IndexFunc(s, func(r rune) bool {
		return !unicode.IsDigit(r)
	})
	if unitIdx < 1 {
		return time.Time{}, validFormatsError(s)
	}

	numStr := s[:unitIdx]
	unit := s[unitIdx:]

	n, err := strconv.Atoi(numStr)
	if err != nil {
		return time.Time{}, validFormatsError(s)
	}

	switch unit {
	case "m":
		return ref.Add(-time.Duration(n) * time.Minute), nil
	case "h":
		return ref.Add(-time.Duration(n) * time.Hour), nil
	case "d":
		return ref.AddDate(0, 0, -n), nil
	case "w":
		return ref.AddDate(0, 0, -n*7), nil
	case "M":
		return time.Time{}, fmt.Errorf("month units are not supported because months have variable length; use days instead (e.g. 30d)")
	default:
		return time.Time{}, validFormatsError(s)
	}
}

func parseAbsolute(s string) (time.Time, error) {
	// Try datetime with timezone offset
	if t, err := time.Parse("2006-01-02T15:04:05-07:00", s); err == nil {
		return t, nil
	}
	// Try datetime without timezone (local)
	if t, err := time.ParseInLocation("2006-01-02T15:04:05", s, time.Local); err == nil {
		return t, nil
	}
	// Try date only (local midnight)
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, nil
	}
	return time.Time{}, validFormatsError(s)
}

func validFormatsError(s string) error {
	return fmt.Errorf("invalid duration %q: valid formats are relative (30m, 24h, 7d, 1w) or absolute (2006-01-02, 2006-01-02T15:04:05, 2006-01-02T15:04:05+07:00)", s)
}
