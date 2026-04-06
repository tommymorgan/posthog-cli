package client_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/client"
)

func TestListEventsUsesCorrectEndpoint(t *testing.T) {
	var gotMethod, gotPath string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		json.NewEncoder(w).Encode(client.EventListResponse{Results: []client.Event{}})
	})
	defer srv.Close()

	c.ListEvents(client.ListEventsOptions{Event: "pageview"})

	if gotMethod != "GET" {
		t.Errorf("expected GET, got %s", gotMethod)
	}
	if gotPath != "/api/projects/12345/events/" {
		t.Errorf("expected /api/projects/12345/events/, got %s", gotPath)
	}
}

func TestListEventsPassesQueryParameters(t *testing.T) {
	var gotParams map[string]string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotParams = map[string]string{
			"event":     r.URL.Query().Get("event"),
			"after":     r.URL.Query().Get("after"),
			"before":    r.URL.Query().Get("before"),
			"person_id": r.URL.Query().Get("person_id"),
			"limit":     r.URL.Query().Get("limit"),
		}
		json.NewEncoder(w).Encode(client.EventListResponse{Results: []client.Event{}})
	})
	defer srv.Close()

	c.ListEvents(client.ListEventsOptions{
		Event:    "signup",
		After:    "2026-04-01T00:00:00Z",
		Before:   "2026-04-05T00:00:00Z",
		PersonID: "user-123",
		Limit:    50,
	})

	if gotParams["event"] != "signup" {
		t.Errorf("expected event=signup, got %q", gotParams["event"])
	}
	if gotParams["after"] != "2026-04-01T00:00:00Z" {
		t.Errorf("expected after param, got %q", gotParams["after"])
	}
	if gotParams["before"] != "2026-04-05T00:00:00Z" {
		t.Errorf("expected before param, got %q", gotParams["before"])
	}
	if gotParams["person_id"] != "user-123" {
		t.Errorf("expected person_id=user-123, got %q", gotParams["person_id"])
	}
	if gotParams["limit"] != "50" {
		t.Errorf("expected limit=50, got %q", gotParams["limit"])
	}
}

func TestListEventsFollowsCursorPagination(t *testing.T) {
	requestCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			next := "http://" + r.Host + "/api/projects/12345/events/?cursor=abc123"
			json.NewEncoder(w).Encode(client.EventListResponse{
				Next: &next,
				Results: []client.Event{
					{ID: "evt-1", Event: "click", Timestamp: "2026-04-05T10:00:00Z"},
				},
			})
		} else {
			json.NewEncoder(w).Encode(client.EventListResponse{
				Results: []client.Event{
					{ID: "evt-2", Event: "click", Timestamp: "2026-04-05T09:00:00Z"},
				},
			})
		}
	}))
	defer srv.Close()

	c := client.New(srv.URL, "phx_testkey", "12345")
	events, err := c.ListEvents(client.ListEventsOptions{Event: "click"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("expected 2 events from pagination, got %d", len(events))
	}
	if requestCount != 2 {
		t.Errorf("expected 2 requests for cursor pagination, got %d", requestCount)
	}
}

func TestListEventsStopsAtLimit(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		next := "http://next"
		json.NewEncoder(w).Encode(client.EventListResponse{
			Next: &next,
			Results: []client.Event{
				{ID: "evt-1", Event: "click", Timestamp: "2026-04-05T10:00:00Z"},
				{ID: "evt-2", Event: "click", Timestamp: "2026-04-05T09:00:00Z"},
				{ID: "evt-3", Event: "click", Timestamp: "2026-04-05T08:00:00Z"},
			},
		})
	})
	defer srv.Close()

	events, err := c.ListEvents(client.ListEventsOptions{Event: "click", Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("expected 2 events (limited), got %d", len(events))
	}
}

func TestListEventsReturnsErrorOnMalformedPaginationURL(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		bad := "://bad-url"
		json.NewEncoder(w).Encode(client.EventListResponse{
			Next: &bad,
			Results: []client.Event{
				{ID: "evt-1", Event: "click", Timestamp: "2026-04-05T10:00:00Z"},
			},
		})
	})
	defer srv.Close()

	_, err := c.ListEvents(client.ListEventsOptions{Event: "click"})
	if err == nil {
		t.Fatal("expected error for malformed pagination URL")
	}
	if !strings.Contains(err.Error(), "pagination URL") {
		t.Errorf("expected error about pagination URL, got: %v", err)
	}
}

func TestCountEventsNestsQueryInsideTopLevelQueryField(t *testing.T) {
	var gotBody map[string]any
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &gotBody)
		json.NewEncoder(w).Encode(client.QueryResponse{
			Results: [][]any{{float64(42)}},
		})
	})
	defer srv.Close()

	c.CountEvents(client.CountEventsOptions{
		Query: "SELECT count() FROM events",
	})

	queryObj, ok := gotBody["query"].(map[string]any)
	if !ok {
		t.Fatalf("expected top-level 'query' to be an object, got %T: %v", gotBody["query"], gotBody)
	}
	if queryObj["kind"] != "HogQLQuery" {
		t.Errorf("expected query.kind = HogQLQuery, got %v", queryObj["kind"])
	}
	if queryObj["query"] != "SELECT count() FROM events" {
		t.Errorf("expected query.query to be the HogQL string, got %v", queryObj["query"])
	}
	if _, hasTopKind := gotBody["kind"]; hasTopKind {
		t.Error("'kind' should not be a top-level field")
	}
}

func TestCountEventsSendsHogQLQuery(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &gotBody)
		json.NewEncoder(w).Encode(client.QueryResponse{
			Results: [][]any{{float64(42)}},
		})
	})
	defer srv.Close()

	c.CountEvents(client.CountEventsOptions{
		Query: "SELECT count() FROM events WHERE event = 'signup' AND timestamp >= toDateTime('2026-04-01T00:00:00Z')",
	})

	if gotMethod != "POST" {
		t.Errorf("expected POST, got %s", gotMethod)
	}
	if gotPath != "/api/projects/12345/query/" {
		t.Errorf("expected /api/projects/12345/query/, got %s", gotPath)
	}

	queryObj, _ := gotBody["query"].(map[string]any)
	kind, _ := queryObj["kind"].(string)
	if kind != "HogQLQuery" {
		t.Errorf("expected query.kind HogQLQuery, got %q", kind)
	}
}

func TestCountEventsReturnsQueryResults(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.QueryResponse{
			Results: [][]any{
				{"2026-04-01", float64(10)},
				{"2026-04-02", float64(20)},
			},
		})
	})
	defer srv.Close()

	resp, err := c.CountEvents(client.CountEventsOptions{
		Query: "SELECT toDate(timestamp), count() FROM events GROUP BY 1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Results) != 2 {
		t.Errorf("expected 2 result rows, got %d", len(resp.Results))
	}
}
