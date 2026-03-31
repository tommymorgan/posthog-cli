package cmd

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/tommymorgan/posthog-cli/internal/client"
)

var validOperators = map[string]bool{
	"exact":         true,
	"is_not":        true,
	"icontains":     true,
	"not_icontains": true,
	"regex":         true,
	"not_regex":     true,
	"gt":            true,
	"lt":            true,
	"gte":           true,
	"lte":           true,
	"is_set":        true,
	"is_not_set":    true,
}

var noValueOperators = map[string]bool{
	"is_set":     true,
	"is_not_set": true,
}

var validKeyPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

func ValidateFlagKey(key string) error {
	if !validKeyPattern.MatchString(key) {
		return fmt.Errorf("invalid flag key %q: must contain only lowercase alphanumeric characters, hyphens, and underscores", key)
	}
	return nil
}

func ParseFilter(raw string) (client.PropertyFilter, error) {
	parts := strings.Fields(raw)
	if len(parts) < 2 {
		return client.PropertyFilter{}, fmt.Errorf("invalid filter %q: expected \"key operator [value]\"", raw)
	}

	key := parts[0]
	operator := parts[1]

	if !validOperators[operator] {
		return client.PropertyFilter{}, fmt.Errorf("unknown operator %q, valid operators: %s",
			operator, strings.Join(validOperatorList(), ", "))
	}

	filter := client.PropertyFilter{
		Key:      key,
		Operator: operator,
		Type:     "person",
	}

	if noValueOperators[operator] {
		return filter, nil
	}

	if len(parts) < 3 {
		return client.PropertyFilter{}, fmt.Errorf("operator %q requires a value", operator)
	}

	filter.Value = strings.Join(parts[2:], " ")
	return filter, nil
}

func ParseFilters(rawFilters []string) ([]client.PropertyFilter, error) {
	var filters []client.PropertyFilter
	for _, raw := range rawFilters {
		f, err := ParseFilter(raw)
		if err != nil {
			return nil, err
		}
		filters = append(filters, f)
	}
	return filters, nil
}

func validOperatorList() []string {
	ops := make([]string, 0, len(validOperators))
	for op := range validOperators {
		ops = append(ops, op)
	}
	slices.Sort(ops)
	return ops
}
