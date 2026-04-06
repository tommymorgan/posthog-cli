package cmd_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func eventsHandler(events []map[string]any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/events/") {
			json.NewEncoder(w).Encode(map[string]any{
				"results": events,
			})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/query/") {
			var body map[string]any
			data, _ := io.ReadAll(r.Body)
			json.Unmarshal(data, &body)

			queryObj, _ := body["query"].(map[string]any)
			query, _ := queryObj["query"].(string)
			if strings.Contains(query, "GROUP BY") {
				json.NewEncoder(w).Encode(map[string]any{
					"results": [][]any{
						{"2026-04-01", 10},
						{"2026-04-02", 20},
					},
				})
			} else {
				json.NewEncoder(w).Encode(map[string]any{
					"results": [][]any{{42}},
				})
			}
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"count": 0, "results": []any{}})
	}
}

func TestEventListShowsEventsInTable(t *testing.T) {
	events := []map[string]any{
		{
			"id": "evt-1", "event": "signup", "timestamp": "2026-04-05T10:30:00Z",
			"distinct_id": "user-123", "properties": map[string]any{},
		},
	}
	srv := setupFlagTestServer(eventsHandler(events))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "list", "--event", "signup", "--since", "7d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "signup") {
		t.Errorf("expected 'signup' in output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "user-123") {
		t.Errorf("expected 'user-123' in output, got:\n%s", stdout)
	}
}

func TestEventListVerboseShowsProperties(t *testing.T) {
	events := []map[string]any{
		{
			"id": "evt-1", "event": "signup", "timestamp": "2026-04-05T10:30:00Z",
			"distinct_id": "user-123", "properties": map[string]any{"plan": "pro"},
		},
	}
	srv := setupFlagTestServer(eventsHandler(events))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "list", "--event", "signup", "--since", "7d", "--verbose")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "PROPERTIES") {
		t.Errorf("expected PROPERTIES column, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "plan=pro") {
		t.Errorf("expected 'plan=pro' in verbose output, got:\n%s", stdout)
	}
}

func TestEventListForSpecificPerson(t *testing.T) {
	var gotPersonID string
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/events/") {
			gotPersonID = r.URL.Query().Get("person_id")
			json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"count": 0, "results": []any{}})
	})
	defer srv.Close()

	executeCommand(srv, "event", "list", "--person", "user-456", "--since", "7d")

	if gotPersonID != "user-456" {
		t.Errorf("expected person_id=user-456, got %q", gotPersonID)
	}
}

func TestEventListWithLimit(t *testing.T) {
	var gotLimit string
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/events/") {
			gotLimit = r.URL.Query().Get("limit")
			json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"count": 0, "results": []any{}})
	})
	defer srv.Close()

	executeCommand(srv, "event", "list", "--event", "click", "--since", "7d", "--limit", "25")

	if gotLimit != "25" {
		t.Errorf("expected limit=25, got %q", gotLimit)
	}
}

func TestEventListRequiresSince(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	_, _, err := executeCommand(srv, "event", "list", "--event", "signup")
	if err == nil {
		t.Fatal("expected error when --since is missing")
	}
	if !strings.Contains(err.Error(), "since") {
		t.Errorf("expected error about 'since', got: %v", err)
	}
}

func TestEventListNoEventsFoundMessage(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler([]map[string]any{}))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "list", "--event", "nonexistent", "--since", "7d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "No events found") {
		t.Errorf("expected 'No events found', got:\n%s", stdout)
	}
}

func TestEventListJSONOutput(t *testing.T) {
	events := []map[string]any{
		{
			"id": "evt-1", "event": "click", "timestamp": "2026-04-05T10:30:00Z",
			"distinct_id": "user-1", "properties": map[string]any{},
		},
	}
	srv := setupFlagTestServer(eventsHandler(events))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "list", "--event", "click", "--since", "7d", "--json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Errorf("expected valid JSON, got error: %v\nOutput:\n%s", err, stdout)
	}
}

func TestEventListWithUTCFlag(t *testing.T) {
	events := []map[string]any{
		{
			"id": "evt-1", "event": "click", "timestamp": "2026-04-05T10:30:00Z",
			"distinct_id": "user-1", "properties": map[string]any{},
		},
	}
	srv := setupFlagTestServer(eventsHandler(events))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "list", "--event", "click", "--since", "7d", "--utc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "10:30:00") {
		t.Errorf("expected UTC time in output, got:\n%s", stdout)
	}
}

func TestEventListWithSinceAndUntil(t *testing.T) {
	var gotAfter, gotBefore string
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/events/") {
			gotAfter = r.URL.Query().Get("after")
			gotBefore = r.URL.Query().Get("before")
			json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"count": 0, "results": []any{}})
	})
	defer srv.Close()

	executeCommand(srv, "event", "list", "--event", "click", "--since", "2026-04-01", "--until", "2026-04-05")

	if gotAfter == "" {
		t.Error("expected after parameter to be set")
	}
	if gotBefore == "" {
		t.Error("expected before parameter to be set")
	}
}

func TestEventCountTotalShowsNumber(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d", "--total")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(stdout) != "42" {
		t.Errorf("expected '42', got %q", strings.TrimSpace(stdout))
	}
}

func TestEventCountGroupedShowsTable(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d", "--group-by", "day")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "PERIOD") {
		t.Errorf("expected PERIOD column, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "2026-04-01") {
		t.Errorf("expected date in output, got:\n%s", stdout)
	}
}

func TestEventCountGroupedWithTotalShowsBoth(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d", "--group-by", "day", "--total")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "Total") {
		t.Errorf("expected 'Total' row, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "30") {
		t.Errorf("expected total of 30, got:\n%s", stdout)
	}
}

func TestEventCountRequiresGroupByOrTotal(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	_, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d")
	if err == nil {
		t.Fatal("expected error when neither --group-by nor --total is specified")
	}
	if !strings.Contains(err.Error(), "group-by") || !strings.Contains(err.Error(), "total") {
		t.Errorf("expected error mentioning group-by and total, got: %v", err)
	}
}

func TestEventCountRequiresSince(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	_, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--total")
	if err == nil {
		t.Fatal("expected error when --since is missing")
	}
	if !strings.Contains(err.Error(), "since") {
		t.Errorf("expected error about 'since', got: %v", err)
	}
}

func TestEventCountRequiresEventName(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	_, _, err := executeCommand(srv, "event", "count", "--since", "7d", "--total")
	if err == nil {
		t.Fatal("expected error when --event is missing")
	}
	if !strings.Contains(err.Error(), "event") {
		t.Errorf("expected error about 'event', got: %v", err)
	}
}

func TestEventCountRejectsInvalidGroupBy(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	_, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d", "--group-by", "month")
	if err == nil {
		t.Fatal("expected error for invalid --group-by value")
	}
	if !strings.Contains(err.Error(), "month") {
		t.Errorf("expected error mentioning the invalid value, got: %v", err)
	}
}

func TestEventCountJSONOutput(t *testing.T) {
	srv := setupFlagTestServer(eventsHandler(nil))
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "count", "--event", "signup", "--since", "7d", "--total", "--json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Errorf("expected valid JSON, got error: %v\nOutput:\n%s", err, stdout)
	}
}

func TestEventCountZeroForNoEvents(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/query/") {
			json.NewEncoder(w).Encode(map[string]any{
				"results": [][]any{{0}},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"count": 0, "results": []any{}})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "event", "count", "--event", "nonexistent", "--since", "7d", "--total")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(stdout) != "0" {
		t.Errorf("expected '0', got %q", strings.TrimSpace(stdout))
	}
}
