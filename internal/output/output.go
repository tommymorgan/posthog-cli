package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/tommymorgan/posthog-cli/internal/client"
)

func PrintFlagTable(w io.Writer, flags []client.FeatureFlag) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "KEY\tDESCRIPTION\tACTIVE\tROLLOUT %\tFILTERS\tCREATED")

	for _, f := range flags {
		active := "No"
		if f.Active {
			active = "Yes"
		}

		rollout := rolloutSummary(f.Filters.Groups)
		filters := filterSummary(f.Filters.Groups)
		created := formatTime(f.Created)

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			f.Key, f.Name, active, rollout, filters, created)
	}

	tw.Flush()
}

func PrintFlagDetail(w io.Writer, f *client.FeatureFlag) {
	fmt.Fprintf(w, "Key:         %s\n", f.Key)
	fmt.Fprintf(w, "Description: %s\n", f.Name)
	fmt.Fprintf(w, "Active:      %v\n", f.Active)
	fmt.Fprintf(w, "ID:          %d\n", f.ID)
	fmt.Fprintf(w, "Created:     %s\n", formatTime(f.Created))

	for i, g := range f.Filters.Groups {
		fmt.Fprintf(w, "\nGroup %d:\n", i+1)
		if g.RolloutPercentage != nil {
			fmt.Fprintf(w, "  Rollout: %.0f%%\n", *g.RolloutPercentage)
		}
		if len(g.Properties) > 0 {
			fmt.Fprintf(w, "  Filters:\n")
			for _, p := range g.Properties {
				fmt.Fprintf(w, "    %s %s %v\n", p.Key, p.Operator, p.Value)
			}
		}
	}
}

func PrintJSON(w io.Writer, v interface{}) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func rolloutSummary(groups []client.ConditionGroup) string {
	if len(groups) == 0 {
		return "-"
	}
	if len(groups) > 1 {
		return "multiple groups"
	}
	if groups[0].RolloutPercentage != nil {
		return fmt.Sprintf("%.0f%%", *groups[0].RolloutPercentage)
	}
	return "-"
}

func filterSummary(groups []client.ConditionGroup) string {
	if len(groups) == 0 {
		return "-"
	}

	total := 0
	for _, g := range groups {
		total += len(g.Properties)
	}

	if total == 0 {
		return "-"
	}

	if len(groups) == 1 && len(groups[0].Properties) <= 2 {
		var parts []string
		for _, p := range groups[0].Properties {
			parts = append(parts, fmt.Sprintf("%s %s %v", p.Key, p.Operator, p.Value))
		}
		return strings.Join(parts, ", ")
	}

	return fmt.Sprintf("%d filters", total)
}

func formatTime(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	return t.UTC().Format("2006-01-02 15:04 UTC")
}
