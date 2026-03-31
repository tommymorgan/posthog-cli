package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tommymorgan/posthog-cli/internal/client"
)

func setupTestServer(handler http.HandlerFunc) (*httptest.Server, *client.Client) {
	srv := httptest.NewServer(handler)
	c := client.New(srv.URL, "phx_testkey", "12345")
	return srv, c
}

func TestClientSendsBearerAuthHeader(t *testing.T) {
	var gotAuth string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	c.ListFeatureFlags(client.ListOptions{})

	if gotAuth != "Bearer phx_testkey" {
		t.Errorf("expected Bearer auth header, got %q", gotAuth)
	}
}

func TestClientSendsUserAgentHeader(t *testing.T) {
	var gotUA string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	c.ListFeatureFlags(client.ListOptions{})

	if !strings.HasPrefix(gotUA, "posthog-cli/") {
		t.Errorf("expected User-Agent starting with 'posthog-cli/', got %q", gotUA)
	}
}

func TestClientSendsContentTypeOnWriteRequests(t *testing.T) {
	var gotCT string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "test"})
	})
	defer srv.Close()

	c.CreateFeatureFlag(client.CreateFlagRequest{
		Key:    "test-flag",
		Active: false,
		Filters: client.FeatureFlagFilters{
			Groups: []client.ConditionGroup{{RolloutPercentage: ptrFloat(100)}},
		},
	})

	if gotCT != "application/json" {
		t.Errorf("expected Content-Type 'application/json', got %q", gotCT)
	}
}

func TestListFeatureFlagsUsesCorrectEndpoint(t *testing.T) {
	var gotPath string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	c.ListFeatureFlags(client.ListOptions{})

	expected := "/api/projects/12345/feature_flags/"
	if gotPath != expected {
		t.Errorf("expected path %q, got %q", expected, gotPath)
	}
}

func TestListFeatureFlagsPassesSearchParam(t *testing.T) {
	var gotSearch string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotSearch = r.URL.Query().Get("search")
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	c.ListFeatureFlags(client.ListOptions{Search: "my-flag"})

	if gotSearch != "my-flag" {
		t.Errorf("expected search param %q, got %q", "my-flag", gotSearch)
	}
}

func TestListFeatureFlagsRespectsLimit(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		results := make([]map[string]interface{}, 5)
		for i := range results {
			results[i] = map[string]interface{}{"id": i + 1, "key": "flag", "filters": map[string]interface{}{"groups": []interface{}{}}}
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 5, "results": results})
	})
	defer srv.Close()

	flags, err := c.ListFeatureFlags(client.ListOptions{Limit: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(flags) != 3 {
		t.Errorf("expected 3 flags, got %d", len(flags))
	}
}

func TestListFeatureFlagsPaginates(t *testing.T) {
	var requestCount int32
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		page := atomic.AddInt32(&requestCount, 1)
		if page == 1 {
			next := "http://next-page"
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count":   2,
				"next":    &next,
				"results": []map[string]interface{}{{"id": 1, "key": "flag-1", "filters": map[string]interface{}{"groups": []interface{}{}}}},
			})
		} else {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count":   2,
				"next":    nil,
				"results": []map[string]interface{}{{"id": 2, "key": "flag-2", "filters": map[string]interface{}{"groups": []interface{}{}}}},
			})
		}
	})
	defer srv.Close()

	flags, err := c.ListFeatureFlags(client.ListOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(flags) != 2 {
		t.Errorf("expected 2 flags after pagination, got %d", len(flags))
	}
	if atomic.LoadInt32(&requestCount) < 2 {
		t.Error("expected at least 2 requests for pagination")
	}
}

func TestGetFeatureFlagReturnsMatchingFlag(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 2,
			"results": []map[string]interface{}{
				{"id": 1, "key": "my-flag", "name": "My Flag", "active": true, "filters": map[string]interface{}{"groups": []interface{}{}}},
				{"id": 2, "key": "my-flag-2", "name": "Other", "active": false, "filters": map[string]interface{}{"groups": []interface{}{}}},
			},
		})
	})
	defer srv.Close()

	flag, err := c.GetFeatureFlag("my-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if flag.Key != "my-flag" {
		t.Errorf("expected key %q, got %q", "my-flag", flag.Key)
	}
	if flag.ID != 1 {
		t.Errorf("expected ID 1, got %d", flag.ID)
	}
}

func TestGetFeatureFlagReturnsErrorWhenNotFound(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count":   0,
			"results": []interface{}{},
		})
	})
	defer srv.Close()

	_, err := c.GetFeatureFlag("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent flag")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' error, got: %v", err)
	}
}

func TestCreateFeatureFlagSendsPostRequest(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "new-flag"})
	})
	defer srv.Close()

	c.CreateFeatureFlag(client.CreateFlagRequest{
		Key:    "new-flag",
		Active: false,
		Filters: client.FeatureFlagFilters{
			Groups: []client.ConditionGroup{{RolloutPercentage: ptrFloat(100)}},
		},
	})

	if gotMethod != "POST" {
		t.Errorf("expected POST, got %s", gotMethod)
	}
	if gotPath != "/api/projects/12345/feature_flags/" {
		t.Errorf("expected correct path, got %s", gotPath)
	}
	if gotBody["key"] != "new-flag" {
		t.Errorf("expected key 'new-flag' in body, got %v", gotBody["key"])
	}
}

func TestUpdateFeatureFlagSendsPatchRequest(t *testing.T) {
	var gotMethod string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		json.NewEncoder(w).Encode(map[string]interface{}{"id": 42, "key": "flag", "filters": map[string]interface{}{"groups": []interface{}{}}})
	})
	defer srv.Close()

	c.UpdateFeatureFlag(42, map[string]interface{}{"active": true})

	if gotMethod != "PATCH" {
		t.Errorf("expected PATCH, got %s", gotMethod)
	}
}

func TestDeleteFeatureFlagSendsDeleteRequest(t *testing.T) {
	var gotMethod, gotPath string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})
	defer srv.Close()

	err := c.DeleteFeatureFlag(42)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != "DELETE" {
		t.Errorf("expected DELETE, got %s", gotMethod)
	}
	if gotPath != "/api/projects/12345/feature_flags/42/" {
		t.Errorf("expected correct path, got %s", gotPath)
	}
}

func TestClientRetriesOn429(t *testing.T) {
	var requestCount int32
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&requestCount, 1)
		if count == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	_, err := c.ListFeatureFlags(client.ListOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if atomic.LoadInt32(&requestCount) != 2 {
		t.Errorf("expected 2 requests (1 retry), got %d", atomic.LoadInt32(&requestCount))
	}
}

func TestClientReturnsErrorAfterMaxRetries(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	defer srv.Close()

	_, err := c.ListFeatureFlags(client.ListOptions{})
	if err == nil {
		t.Fatal("expected error after max retries")
	}
	if !strings.Contains(err.Error(), "rate limited") {
		t.Errorf("expected 'rate limited' error, got: %v", err)
	}
}

func TestClientCallsOnRetryCallback(t *testing.T) {
	var retryAttempts []int
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	defer srv.Close()

	c.SetOnRetry(func(attempt int, wait time.Duration) {
		retryAttempts = append(retryAttempts, attempt)
	})

	c.ListFeatureFlags(client.ListOptions{})

	if len(retryAttempts) != 3 {
		t.Errorf("expected 3 retry callbacks, got %d", len(retryAttempts))
	}
}

func TestClientReturnsAPIErrors(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"detail": "Not found."}`))
	})
	defer srv.Close()

	_, err := c.ListFeatureFlags(client.ListOptions{})
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("expected error to contain status code, got: %v", err)
	}
}

func TestClientIgnoresUnknownJSONFields(t *testing.T) {
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{
					"id":                 1,
					"key":                "test",
					"name":               "Test",
					"active":             true,
					"unknown_new_field":  "should be ignored",
					"another_new_field":  42,
					"filters":            map[string]interface{}{"groups": []interface{}{}},
				},
			},
		})
	})
	defer srv.Close()

	flags, err := c.ListFeatureFlags(client.ListOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(flags) != 1 {
		t.Fatalf("expected 1 flag, got %d", len(flags))
	}
	if flags[0].Key != "test" {
		t.Errorf("expected key 'test', got %q", flags[0].Key)
	}
}

func TestListProjectsUsesCorrectEndpoint(t *testing.T) {
	var gotPath string
	srv, c := setupTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		json.NewEncoder(w).Encode(map[string]interface{}{
			"results": []map[string]interface{}{
				{"id": 1, "name": "My Project"},
			},
		})
	})
	defer srv.Close()

	projects, err := c.ListProjects()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotPath != "/api/projects/" {
		t.Errorf("expected path '/api/projects/', got %q", gotPath)
	}
	if len(projects) != 1 || projects[0].Name != "My Project" {
		t.Errorf("unexpected projects: %+v", projects)
	}
}

func ptrFloat(f float64) *float64 {
	return &f
}
