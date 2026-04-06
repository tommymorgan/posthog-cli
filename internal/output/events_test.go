package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tommymorgan/posthog-cli/internal/client"
	"github.com/tommymorgan/posthog-cli/internal/output"
)

func TestPrintEventTableShowsTimestampEventPerson(t *testing.T) {
	events := []client.Event{
		{
			ID:        "evt-1",
			Event:     "signup",
			Timestamp: "2026-04-05T10:30:00Z",
			PersonID:  "user-123",
		},
	}

	var buf bytes.Buffer
	output.PrintEventTable(&buf, events, false, time.UTC)
	got := buf.String()

	for _, col := range []string{"TIMESTAMP", "EVENT", "PERSON"} {
		if !strings.Contains(got, col) {
			t.Errorf("expected column %q in table, got:\n%s", col, got)
		}
	}
	if !strings.Contains(got, "signup") {
		t.Errorf("expected event name in table, got:\n%s", got)
	}
	if !strings.Contains(got, "user-123") {
		t.Errorf("expected person ID in table, got:\n%s", got)
	}
}

func TestPrintEventTableTimestampFormat(t *testing.T) {
	events := []client.Event{
		{
			ID:        "evt-1",
			Event:     "click",
			Timestamp: "2026-04-05T10:30:00Z",
			PersonID:  "user-1",
		},
	}

	var buf bytes.Buffer
	output.PrintEventTable(&buf, events, true, time.UTC)
	got := buf.String()

	if strings.Contains(got, "2026-04-05T10:30:00Z") {
		t.Errorf("expected formatted timestamp, got raw RFC3339:\n%s", got)
	}
	if !strings.Contains(got, "2026-04-05 10:30:00") {
		t.Errorf("expected formatted timestamp '2026-04-05 10:30:00', got:\n%s", got)
	}
}

func TestPrintEventTableVerboseShowsProperties(t *testing.T) {
	events := []client.Event{
		{
			ID:        "evt-1",
			Event:     "signup",
			Timestamp: "2026-04-05T10:30:00Z",
			PersonID:  "user-123",
			Properties: map[string]any{
				"plan": "pro",
			},
		},
	}

	var buf bytes.Buffer
	output.PrintEventTable(&buf, events, true, time.UTC)
	got := buf.String()

	if !strings.Contains(got, "PROPERTIES") {
		t.Errorf("expected PROPERTIES column in verbose mode, got:\n%s", got)
	}
	if !strings.Contains(got, "plan=pro") {
		t.Errorf("expected property key=value in verbose output, got:\n%s", got)
	}
}

func TestPrintEventTableVerboseShowsMultiplePropertiesSorted(t *testing.T) {
	events := []client.Event{
		{
			ID:        "evt-1",
			Event:     "signup",
			Timestamp: "2026-04-05T10:30:00Z",
			PersonID:  "user-1",
			Properties: map[string]any{
				"plan":    "pro",
				"browser": "chrome",
			},
		},
	}

	var buf bytes.Buffer
	output.PrintEventTable(&buf, events, true, time.UTC)
	got := buf.String()

	if !strings.Contains(got, "browser=chrome plan=pro") {
		t.Errorf("expected sorted properties, got:\n%s", got)
	}
}

func TestPrintEventTableShowsNoEventsFound(t *testing.T) {
	var buf bytes.Buffer
	output.PrintEventTable(&buf, []client.Event{}, false, time.Local)
	got := buf.String()

	if !strings.Contains(got, "No events found") {
		t.Errorf("expected 'No events found' for empty results, got:\n%s", got)
	}
}

func TestPrintCountTableShowsPeriodAndCount(t *testing.T) {
	rows := []output.CountRow{
		{Period: "2026-04-01", Count: 10},
		{Period: "2026-04-02", Count: 20},
	}

	var buf bytes.Buffer
	output.PrintCountTable(&buf, rows, false)
	got := buf.String()

	for _, col := range []string{"PERIOD", "COUNT"} {
		if !strings.Contains(got, col) {
			t.Errorf("expected column %q, got:\n%s", col, got)
		}
	}
	if !strings.Contains(got, "10") || !strings.Contains(got, "20") {
		t.Errorf("expected counts in output, got:\n%s", got)
	}
}

func TestPrintCountTableShowsTotalRow(t *testing.T) {
	rows := []output.CountRow{
		{Period: "2026-04-01", Count: 10},
		{Period: "2026-04-02", Count: 20},
	}

	var buf bytes.Buffer
	output.PrintCountTable(&buf, rows, true)
	got := buf.String()

	if !strings.Contains(got, "Total") {
		t.Errorf("expected 'Total' row, got:\n%s", got)
	}
	if !strings.Contains(got, "30") {
		t.Errorf("expected total of 30, got:\n%s", got)
	}
}

func TestPrintCountTotalOutputsOnlyNumber(t *testing.T) {
	var buf bytes.Buffer
	output.PrintCountTotal(&buf, 42)
	got := strings.TrimSpace(buf.String())

	if got != "42" {
		t.Errorf("expected just '42', got %q", got)
	}
}

func TestPrintCountTotalShowsZeroForEmpty(t *testing.T) {
	var buf bytes.Buffer
	output.PrintCountTotal(&buf, 0)
	got := strings.TrimSpace(buf.String())

	if got != "0" {
		t.Errorf("expected '0', got %q", got)
	}
}

func TestPrintEventTableUTCTimestamps(t *testing.T) {
	events := []client.Event{
		{
			ID:        "evt-1",
			Event:     "click",
			Timestamp: "2026-04-05T10:30:00Z",
			PersonID:  "user-1",
		},
	}

	var buf bytes.Buffer
	output.PrintEventTable(&buf, events, false, time.UTC)
	got := buf.String()

	if !strings.Contains(got, "10:30:00") {
		t.Errorf("expected UTC time in output, got:\n%s", got)
	}
}

func TestPrintCountTableEmptyShowsNoRows(t *testing.T) {
	var buf bytes.Buffer
	output.PrintCountTable(&buf, []output.CountRow{}, false)
	got := buf.String()

	if !strings.Contains(got, "PERIOD") {
		t.Errorf("expected header even for empty table, got:\n%s", got)
	}
}

func TestPrintEventsJSONOutputsValidJSON(t *testing.T) {
	events := []client.Event{
		{ID: "evt-1", Event: "click", Timestamp: "2026-04-05T10:30:00Z", PersonID: "u1"},
	}

	var buf bytes.Buffer
	err := output.PrintJSON(&buf, events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Errorf("expected valid JSON, got error: %v\nOutput:\n%s", err, buf.String())
	}
}
