package cmd_test

import (
	"strings"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/cmd"
)

func TestParseFilterExtractsKeyOperatorValue(t *testing.T) {
	f, err := cmd.ParseFilter("email icontains @example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if f.Key != "email" {
		t.Errorf("expected key 'email', got %q", f.Key)
	}
	if f.Operator != "icontains" {
		t.Errorf("expected operator 'icontains', got %q", f.Operator)
	}
	if f.Value != "@example.com" {
		t.Errorf("expected value '@example.com', got %v", f.Value)
	}
	if f.Type != "person" {
		t.Errorf("expected type 'person', got %q", f.Type)
	}
}

func TestParseFilterSupportsValuesWithSpaces(t *testing.T) {
	f, err := cmd.ParseFilter("city exact New York")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if f.Value != "New York" {
		t.Errorf("expected value 'New York', got %v", f.Value)
	}
}

func TestParseFilterIsSetRequiresNoValue(t *testing.T) {
	f, err := cmd.ParseFilter("email is_set")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if f.Key != "email" {
		t.Errorf("expected key 'email', got %q", f.Key)
	}
	if f.Operator != "is_set" {
		t.Errorf("expected operator 'is_set', got %q", f.Operator)
	}
	if f.Value != nil {
		t.Errorf("expected nil value for is_set, got %v", f.Value)
	}
}

func TestParseFilterIsNotSetRequiresNoValue(t *testing.T) {
	f, err := cmd.ParseFilter("email is_not_set")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if f.Operator != "is_not_set" {
		t.Errorf("expected operator 'is_not_set', got %q", f.Operator)
	}
	if f.Value != nil {
		t.Errorf("expected nil value for is_not_set, got %v", f.Value)
	}
}

func TestParseFilterRejectsUnknownOperator(t *testing.T) {
	_, err := cmd.ParseFilter("email unknown_op test")
	if err == nil {
		t.Fatal("expected error for unknown operator")
	}
	if !strings.Contains(err.Error(), "unknown operator") {
		t.Errorf("expected 'unknown operator' error, got: %v", err)
	}
}

func TestParseFilterRejectsOperatorWithoutValue(t *testing.T) {
	_, err := cmd.ParseFilter("email exact")
	if err == nil {
		t.Fatal("expected error for missing value")
	}
	if !strings.Contains(err.Error(), "requires a value") {
		t.Errorf("expected 'requires a value' error, got: %v", err)
	}
}

func TestParseFilterRejectsTooFewParts(t *testing.T) {
	_, err := cmd.ParseFilter("email")
	if err == nil {
		t.Fatal("expected error for single token")
	}
}

func TestValidateFlagKeyAcceptsValidKeys(t *testing.T) {
	validKeys := []string{"my-flag", "my_flag", "flag123", "a", "test-flag-v2"}
	for _, key := range validKeys {
		if err := cmd.ValidateFlagKey(key); err != nil {
			t.Errorf("expected key %q to be valid, got error: %v", key, err)
		}
	}
}

func TestValidateFlagKeyRejectsInvalidKeys(t *testing.T) {
	invalidKeys := []string{"My-Flag", "flag with spaces", "flag.name", "flag@name", "FLAG", ""}
	for _, key := range invalidKeys {
		if err := cmd.ValidateFlagKey(key); err == nil {
			t.Errorf("expected key %q to be invalid", key)
		}
	}
}

func TestParseFiltersReturnsMultipleFilters(t *testing.T) {
	raw := []string{
		"email icontains @example.com",
		"role exact admin",
	}

	filters, err := cmd.ParseFilters(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filters) != 2 {
		t.Fatalf("expected 2 filters, got %d", len(filters))
	}
	if filters[0].Key != "email" {
		t.Errorf("expected first filter key 'email', got %q", filters[0].Key)
	}
	if filters[1].Key != "role" {
		t.Errorf("expected second filter key 'role', got %q", filters[1].Key)
	}
}

func TestParseFilterAcceptsAllValidOperators(t *testing.T) {
	operators := []string{
		"exact", "is_not", "icontains", "not_icontains",
		"regex", "not_regex", "gt", "lt", "gte", "lte",
	}

	for _, op := range operators {
		_, err := cmd.ParseFilter("key " + op + " value")
		if err != nil {
			t.Errorf("expected operator %q to be valid, got error: %v", op, err)
		}
	}
}
