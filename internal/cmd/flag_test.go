package cmd_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/cmd"
)

func setupFlagTestServer(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

func executeCommand(srv *httptest.Server, args ...string) (string, string, error) {
	rootCmd := cmd.NewRootCmd()
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	fullArgs := append([]string{
		"--api-key", "phx_test",
		"--project-id", "12345",
		"--host", srv.URL,
	}, args...)
	rootCmd.SetArgs(fullArgs)

	err := rootCmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestFlagListShowsFlagsInTable(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{
					"id": 1, "key": "my-flag", "name": "My Flag", "active": true,
					"created_at": "2026-03-31T12:00:00Z",
					"filters":    map[string]interface{}{"groups": []map[string]interface{}{{"rollout_percentage": 100, "properties": []interface{}{}}}},
				},
			},
		})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "list")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "my-flag") {
		t.Errorf("expected output to contain 'my-flag', got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Yes") {
		t.Errorf("expected output to show active as 'Yes', got:\n%s", stdout)
	}
}

func TestFlagListShowsEmptyTableForNoFlags(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count":   0,
			"results": []interface{}{},
		})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "list")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "KEY") {
		t.Errorf("expected table header, got:\n%s", stdout)
	}
}

func TestFlagListJSON(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{"id": 1, "key": "flag-1", "active": true, "filters": map[string]interface{}{"groups": []interface{}{}}},
			},
		})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "list", "--json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Errorf("expected valid JSON output, got:\n%s", stdout)
	}
}

func TestFlagListPassesSearchParam(t *testing.T) {
	var gotSearch string
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		gotSearch = r.URL.Query().Get("search")
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	executeCommand(srv, "flag", "list", "--search", "my-flag")

	if gotSearch != "my-flag" {
		t.Errorf("expected search param 'my-flag', got %q", gotSearch)
	}
}

func TestFlagListRespectsLimit(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		results := make([]map[string]interface{}, 5)
		for i := range results {
			results[i] = map[string]interface{}{
				"id": i + 1, "key": "flag", "filters": map[string]interface{}{"groups": []interface{}{}},
			}
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 5, "results": results})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "list", "--limit", "2", "--json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var flags []interface{}
	json.Unmarshal([]byte(stdout), &flags)
	if len(flags) != 2 {
		t.Errorf("expected 2 flags with --limit 2, got %d", len(flags))
	}
}

func TestFlagGetShowsFlagDetail(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{
					"id": 1, "key": "my-flag", "name": "My Flag", "active": true,
					"created_at": "2026-03-31T12:00:00Z",
					"filters": map[string]interface{}{
						"groups": []map[string]interface{}{
							{"rollout_percentage": 75, "properties": []map[string]interface{}{
								{"key": "email", "operator": "icontains", "value": "@example.com", "type": "person"},
							}},
						},
					},
				},
			},
		})
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "get", "my-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, expected := range []string{"Key:", "my-flag", "Rollout: 75%", "email icontains"} {
		if !strings.Contains(stdout, expected) {
			t.Errorf("expected output to contain %q, got:\n%s", expected, stdout)
		}
	}
}

func TestFlagGetReturnsErrorForNonexistentFlag(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"count": 0, "results": []interface{}{}})
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "get", "nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent flag")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' error, got: %v", err)
	}
}

func TestFlagCreateSendsCorrectRequest(t *testing.T) {
	var gotBody map[string]interface{}
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "new-flag"})
		}
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "create", "new-flag",
		"--description", "A new flag",
		"--rollout", "50",
		"--filter", "email icontains @example.com",
		"--active",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(stdout, "Created feature flag") {
		t.Errorf("expected creation message, got:\n%s", stdout)
	}

	if gotBody["key"] != "new-flag" {
		t.Errorf("expected key 'new-flag', got %v", gotBody["key"])
	}
	if gotBody["active"] != true {
		t.Errorf("expected active true, got %v", gotBody["active"])
	}
}

func TestFlagCreateValidatesKey(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "create", "Invalid-Key")
	if err == nil {
		t.Fatal("expected error for invalid key")
	}
	if !strings.Contains(err.Error(), "invalid flag key") {
		t.Errorf("expected 'invalid flag key' error, got: %v", err)
	}
}

func TestFlagCreateDefaultsToInactiveWith100Rollout(t *testing.T) {
	var gotBody map[string]interface{}
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "simple"})
		}
	})
	defer srv.Close()

	executeCommand(srv, "flag", "create", "simple")

	if gotBody["active"] != false {
		t.Errorf("expected active false by default, got %v", gotBody["active"])
	}

	filters := gotBody["filters"].(map[string]interface{})
	groups := filters["groups"].([]interface{})
	group := groups[0].(map[string]interface{})
	if group["rollout_percentage"] != float64(100) {
		t.Errorf("expected rollout 100, got %v", group["rollout_percentage"])
	}
}

func TestFlagToggleFlipsActiveState(t *testing.T) {
	var gotUpdates map[string]interface{}
	requestCount := 0
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count": 1,
				"results": []map[string]interface{}{
					{"id": 1, "key": "my-flag", "active": true, "filters": map[string]interface{}{"groups": []interface{}{}}},
				},
			})
		} else if r.Method == "PATCH" {
			json.NewDecoder(r.Body).Decode(&gotUpdates)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "my-flag", "active": false, "filters": map[string]interface{}{"groups": []interface{}{}}})
		}
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "toggle", "my-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotUpdates["active"] != false {
		t.Errorf("expected toggle to set active=false, got %v", gotUpdates["active"])
	}
	if !strings.Contains(stdout, "off") {
		t.Errorf("expected toggle message to say 'off', got:\n%s", stdout)
	}
}

func TestFlagUpdateRefusesMultiRuleRolloutChange(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{
					"id": 1, "key": "multi-flag", "active": true,
					"filters": map[string]interface{}{
						"groups": []map[string]interface{}{
							{"rollout_percentage": 100, "properties": []interface{}{}},
							{"rollout_percentage": 50, "properties": []interface{}{}},
						},
					},
				},
			},
		})
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "update", "multi-flag", "--rollout", "75")
	if err == nil {
		t.Fatal("expected error for multi-rule flag update")
	}
	if !strings.Contains(err.Error(), "rollout groups") {
		t.Errorf("expected 'rollout groups' error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "web UI") {
		t.Errorf("expected 'web UI' suggestion, got: %v", err)
	}
}

func TestFlagToggleWorksOnMultiRuleFlag(t *testing.T) {
	var gotUpdates map[string]interface{}
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count": 1,
				"results": []map[string]interface{}{
					{
						"id": 1, "key": "multi-flag", "active": true,
						"filters": map[string]interface{}{
							"groups": []map[string]interface{}{
								{"rollout_percentage": 100},
								{"rollout_percentage": 50},
							},
						},
					},
				},
			})
		} else if r.Method == "PATCH" {
			json.NewDecoder(r.Body).Decode(&gotUpdates)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "multi-flag", "active": false, "filters": map[string]interface{}{"groups": []interface{}{}}})
		}
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "toggle", "multi-flag")
	if err != nil {
		t.Fatalf("unexpected error toggling multi-rule flag: %v", err)
	}

	// Should only change active, not touch filters
	if _, hasFilters := gotUpdates["filters"]; hasFilters {
		t.Error("toggle should not modify filters on multi-rule flag")
	}
}

func TestFlagDeleteWithYesSkipsConfirmation(t *testing.T) {
	deleted := false
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count": 1,
				"results": []map[string]interface{}{
					{"id": 1, "key": "doomed-flag", "active": false, "filters": map[string]interface{}{"groups": []interface{}{}}},
				},
			})
		} else if r.Method == "DELETE" {
			deleted = true
			w.WriteHeader(http.StatusNoContent)
		}
	})
	defer srv.Close()

	stdout, _, err := executeCommand(srv, "flag", "delete", "doomed-flag", "--yes")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !deleted {
		t.Error("expected flag to be deleted")
	}
	if !strings.Contains(stdout, "Deleted feature flag") {
		t.Errorf("expected deletion message, got:\n%s", stdout)
	}
}

func TestFlagUpdateSingleRuleRollout(t *testing.T) {
	var gotUpdates map[string]interface{}
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count": 1,
				"results": []map[string]interface{}{
					{
						"id": 1, "key": "single-flag", "active": true,
						"filters": map[string]interface{}{
							"groups": []map[string]interface{}{
								{"rollout_percentage": 100, "properties": []interface{}{}},
							},
						},
					},
				},
			})
		} else if r.Method == "PATCH" {
			json.NewDecoder(r.Body).Decode(&gotUpdates)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "single-flag", "active": true, "filters": map[string]interface{}{"groups": []interface{}{}}})
		}
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "update", "single-flag", "--rollout", "50")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotUpdates == nil {
		t.Fatal("expected PATCH to be called")
	}

	filters, ok := gotUpdates["filters"].(map[string]interface{})
	if !ok {
		t.Fatal("expected filters in update")
	}
	groups := filters["groups"].([]interface{})
	group := groups[0].(map[string]interface{})
	if group["rollout_percentage"] != float64(50) {
		t.Errorf("expected rollout 50, got %v", group["rollout_percentage"])
	}
}

func TestNoAPIKeyShowsHelpfulError(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {})
	defer srv.Close()

	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{
		"--host", srv.URL,
		"flag", "list",
	})

	// Clear env vars and prevent config file from being read
	t.Setenv("POSTHOG_API_KEY", "")
	t.Setenv("POSTHOG_PROJECT_ID", "")
	t.Setenv("HOME", t.TempDir())

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
	if !strings.Contains(err.Error(), "API key") {
		t.Errorf("expected helpful error about API key, got: %v", err)
	}
}

func TestAPIErrorShowsStatusCode(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"detail": "Authentication credentials were not provided."}`))
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "list")
	if err == nil {
		t.Fatal("expected error for API failure")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("expected error to contain status code 403, got: %v", err)
	}
}

func TestFlagUpdateReturnsErrorWhenNoUpdatesSpecified(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{"id": 1, "key": "my-flag", "active": true, "filters": map[string]interface{}{
					"groups": []map[string]interface{}{{"rollout_percentage": 100, "properties": []interface{}{}}},
				}},
			},
		})
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "update", "my-flag")
	if err == nil {
		t.Fatal("expected error when no updates specified")
	}
	if !strings.Contains(err.Error(), "no updates specified") {
		t.Errorf("expected 'no updates specified' error, got: %v", err)
	}
}

func TestFlagUpdateActiveFlag(t *testing.T) {
	var gotUpdates map[string]interface{}
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"count": 1,
				"results": []map[string]interface{}{
					{"id": 1, "key": "my-flag", "active": false, "filters": map[string]interface{}{
						"groups": []map[string]interface{}{{"rollout_percentage": 100, "properties": []interface{}{}}},
					}},
				},
			})
		} else if r.Method == "PATCH" {
			json.NewDecoder(r.Body).Decode(&gotUpdates)
			json.NewEncoder(w).Encode(map[string]interface{}{"id": 1, "key": "my-flag", "active": true, "filters": map[string]interface{}{"groups": []interface{}{}}})
		}
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "update", "my-flag", "--active")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotUpdates["active"] != true {
		t.Errorf("expected active=true, got %v", gotUpdates["active"])
	}
}

func TestFlagUpdateRejectsActiveAndInactive(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{"id": 1, "key": "my-flag", "active": false, "filters": map[string]interface{}{
					"groups": []map[string]interface{}{{"rollout_percentage": 100, "properties": []interface{}{}}},
				}},
			},
		})
	})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "update", "my-flag", "--active", "--inactive")
	if err == nil {
		t.Fatal("expected error when both --active and --inactive specified")
	}
}

func TestFlagDeleteInNonInteractiveModeRequiresYes(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count": 1,
			"results": []map[string]interface{}{
				{"id": 1, "key": "my-flag", "active": false, "filters": map[string]interface{}{"groups": []interface{}{}}},
			},
		})
	})
	defer srv.Close()

	// Override isTerminal to simulate non-interactive mode
	cmd.SetIsTerminalFunc(func() bool { return false })
	defer cmd.SetIsTerminalFunc(nil)

	_, _, err := executeCommand(srv, "flag", "delete", "my-flag")
	if err == nil {
		t.Fatal("expected error in non-interactive mode without --yes")
	}
	if !strings.Contains(err.Error(), "non-interactive") {
		t.Errorf("expected 'non-interactive' error, got: %v", err)
	}
}

func TestFlagCreateRejectsInvalidRollout(t *testing.T) {
	srv := setupFlagTestServer(func(w http.ResponseWriter, r *http.Request) {})
	defer srv.Close()

	_, _, err := executeCommand(srv, "flag", "create", "test-flag", "--rollout", "150")
	if err == nil {
		t.Fatal("expected error for rollout > 100")
	}
	if !strings.Contains(err.Error(), "between 0 and 100") {
		t.Errorf("expected rollout validation error, got: %v", err)
	}
}
