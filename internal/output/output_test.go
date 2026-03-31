package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/client"
	"github.com/tommymorgan/posthog-cli/internal/output"
)

func ptrFloat(f float64) *float64 {
	return &f
}

func TestPrintFlagTableShowsCorrectColumns(t *testing.T) {
	flags := []client.FeatureFlag{
		{
			ID: 1, Key: "test-flag", Name: "Test Flag", Active: true,
			Created: "2026-03-31T12:00:00Z",
			Filters: client.FeatureFlagFilters{
				Groups: []client.ConditionGroup{{RolloutPercentage: ptrFloat(50)}},
			},
		},
	}

	var buf bytes.Buffer
	output.PrintFlagTable(&buf, flags)
	got := buf.String()

	for _, col := range []string{"KEY", "DESCRIPTION", "ACTIVE", "ROLLOUT %", "FILTERS", "CREATED"} {
		if !strings.Contains(got, col) {
			t.Errorf("expected table to contain column %q, got:\n%s", col, got)
		}
	}
}

func TestPrintFlagTableShowsActiveAsYesNo(t *testing.T) {
	flags := []client.FeatureFlag{
		{Key: "on", Active: true, Filters: client.FeatureFlagFilters{Groups: []client.ConditionGroup{{RolloutPercentage: ptrFloat(100)}}}},
		{Key: "off", Active: false, Filters: client.FeatureFlagFilters{Groups: []client.ConditionGroup{{RolloutPercentage: ptrFloat(100)}}}},
	}

	var buf bytes.Buffer
	output.PrintFlagTable(&buf, flags)
	lines := strings.Split(buf.String(), "\n")

	// Line 1 is header, line 2 is "on" flag, line 3 is "off" flag
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "Yes") {
		t.Errorf("expected active flag to show 'Yes', got: %s", lines[1])
	}
	if !strings.Contains(lines[2], "No") {
		t.Errorf("expected inactive flag to show 'No', got: %s", lines[2])
	}
}

func TestPrintFlagTableShowsMultipleGroupsForMultiRuleFlags(t *testing.T) {
	flags := []client.FeatureFlag{
		{
			Key: "multi", Active: true,
			Filters: client.FeatureFlagFilters{
				Groups: []client.ConditionGroup{
					{RolloutPercentage: ptrFloat(100)},
					{RolloutPercentage: ptrFloat(50)},
				},
			},
		},
	}

	var buf bytes.Buffer
	output.PrintFlagTable(&buf, flags)

	if !strings.Contains(buf.String(), "multiple groups") {
		t.Errorf("expected 'multiple groups' for multi-rule flag, got:\n%s", buf.String())
	}
}

func TestPrintFlagTableShowsEmptyTableForNoFlags(t *testing.T) {
	var buf bytes.Buffer
	output.PrintFlagTable(&buf, []client.FeatureFlag{})
	got := buf.String()

	// Should still have header
	if !strings.Contains(got, "KEY") {
		t.Errorf("expected table header even for empty list, got:\n%s", got)
	}
}

func TestPrintFlagDetailShowsAllGroups(t *testing.T) {
	flag := &client.FeatureFlag{
		ID: 1, Key: "test", Name: "Test", Active: true,
		Created: "2026-03-31T12:00:00Z",
		Filters: client.FeatureFlagFilters{
			Groups: []client.ConditionGroup{
				{
					RolloutPercentage: ptrFloat(100),
					Properties: []client.PropertyFilter{
						{Key: "email", Operator: "icontains", Value: "@example.com", Type: "person"},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	output.PrintFlagDetail(&buf, flag)
	got := buf.String()

	for _, expected := range []string{"Key:", "Description:", "Active:", "Group 1:", "Rollout: 100%", "email icontains"} {
		if !strings.Contains(got, expected) {
			t.Errorf("expected detail to contain %q, got:\n%s", expected, got)
		}
	}
}

func TestPrintJSONOutputsValidJSON(t *testing.T) {
	flags := []client.FeatureFlag{
		{ID: 1, Key: "test", Active: true},
	}

	var buf bytes.Buffer
	err := output.PrintJSON(&buf, flags)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Errorf("output is not valid JSON: %v\nOutput:\n%s", err, buf.String())
	}
}

func TestPrintFlagTableShowsFilterSummary(t *testing.T) {
	flags := []client.FeatureFlag{
		{
			Key: "filtered", Active: true,
			Filters: client.FeatureFlagFilters{
				Groups: []client.ConditionGroup{
					{
						RolloutPercentage: ptrFloat(100),
						Properties: []client.PropertyFilter{
							{Key: "email", Operator: "icontains", Value: "@example.com", Type: "person"},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	output.PrintFlagTable(&buf, flags)

	if !strings.Contains(buf.String(), "email icontains") {
		t.Errorf("expected filter summary in table, got:\n%s", buf.String())
	}
}
