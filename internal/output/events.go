package output

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/tommymorgan/posthog-cli/internal/client"
)

const timestampFormat = "2006-01-02 15:04:05"

// CountRow represents a single row in a grouped count result.
type CountRow struct {
	Period string `json:"period"`
	Count  int64  `json:"count"`
}

// PrintEventTable writes events as a formatted table. If verbose is true,
// a Properties column is included. Timestamps are displayed in loc.
func PrintEventTable(w io.Writer, events []client.Event, verbose bool, loc *time.Location) {
	if len(events) == 0 {
		fmt.Fprintln(w, "No events found")
		return
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if verbose {
		fmt.Fprintln(tw, "TIMESTAMP\tEVENT\tPERSON\tPROPERTIES")
	} else {
		fmt.Fprintln(tw, "TIMESTAMP\tEVENT\tPERSON")
	}

	for _, e := range events {
		ts := formatEventTime(e.Timestamp, loc)
		if verbose {
			props := formatProperties(e.Properties)
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", ts, e.Event, e.PersonID, props)
		} else {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", ts, e.Event, e.PersonID)
		}
	}

	tw.Flush()
}

// PrintCountTable writes count rows as a formatted table. If showTotal is true,
// a total row is appended.
func PrintCountTable(w io.Writer, rows []CountRow, showTotal bool) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PERIOD\tCOUNT")

	var total int64
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%d\n", r.Period, r.Count)
		total += r.Count
	}

	if showTotal {
		fmt.Fprintf(tw, "Total\t%d\n", total)
	}

	tw.Flush()
}

// PrintCountTotal writes just the count number to the writer.
func PrintCountTotal(w io.Writer, count int64) {
	fmt.Fprintln(w, count)
}

func formatEventTime(ts string, loc *time.Location) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	return t.In(loc).Format(timestampFormat)
}

func formatProperties(props map[string]any) string {
	if len(props) == 0 {
		return ""
	}

	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, props[k]))
	}
	return strings.Join(parts, " ")
}
