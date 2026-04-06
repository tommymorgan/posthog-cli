package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tommymorgan/posthog-cli/internal/client"
	"github.com/tommymorgan/posthog-cli/internal/duration"
	"github.com/tommymorgan/posthog-cli/internal/output"
)

type timeRange struct {
	since time.Time
	until time.Time
}

func parseTimeRange(cmd *cobra.Command) (timeRange, error) {
	sinceStr, _ := cmd.Flags().GetString("since")
	if sinceStr == "" {
		return timeRange{}, fmt.Errorf("--since is required (e.g. 7d, 24h, 2026-04-01)")
	}

	now := time.Now()
	since, err := duration.Parse(sinceStr, now)
	if err != nil {
		return timeRange{}, err
	}

	until := now
	untilStr, _ := cmd.Flags().GetString("until")
	if untilStr != "" {
		until, err = duration.Parse(untilStr, now)
		if err != nil {
			return timeRange{}, err
		}
	}

	if err := duration.ValidateRange(since, until); err != nil {
		return timeRange{}, err
	}

	return timeRange{since: since, until: until}, nil
}

func newEventCmd() *cobra.Command {
	eventCmd := &cobra.Command{
		Use:   "event",
		Short: "Query PostHog events",
		Long:  "List and count events captured by PostHog.",
	}

	eventCmd.AddCommand(newEventListCmd())
	eventCmd.AddCommand(newEventCountCmd())

	return eventCmd
}

func newEventListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List events",
		RunE:  runEventList,
	}
	cmd.Flags().String("event", "", "Filter by event name")
	cmd.Flags().String("since", "", "Start of time range (required, e.g. 7d, 2026-04-01)")
	cmd.Flags().String("until", "", "End of time range (defaults to now)")
	cmd.Flags().String("person", "", "Filter by person distinct ID")
	cmd.Flags().Int("limit", 100, "Maximum number of events to return")
	cmd.Flags().Bool("verbose", false, "Show event properties")
	cmd.Flags().Bool("json", false, "Output as JSON")
	cmd.Flags().Bool("utc", false, "Display timestamps in UTC")
	return cmd
}

func runEventList(cmd *cobra.Command, args []string) error {
	tr, err := parseTimeRange(cmd)
	if err != nil {
		return err
	}

	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	eventName, _ := cmd.Flags().GetString("event")
	person, _ := cmd.Flags().GetString("person")
	limit, _ := cmd.Flags().GetInt("limit")
	asJSON, _ := cmd.Flags().GetBool("json")
	verbose, _ := cmd.Flags().GetBool("verbose")
	useUTC, _ := cmd.Flags().GetBool("utc")

	events, err := c.ListEvents(client.ListEventsOptions{
		Event:    eventName,
		After:    tr.since.UTC().Format(time.RFC3339),
		Before:   tr.until.UTC().Format(time.RFC3339),
		PersonID: person,
		Limit:    limit,
	})
	if err != nil {
		return err
	}

	if asJSON {
		return output.PrintJSON(cmd.OutOrStdout(), events)
	}

	loc := time.Local
	if useUTC {
		loc = time.UTC
	}
	output.PrintEventTable(cmd.OutOrStdout(), events, verbose, loc)
	return nil
}

func newEventCountCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "count",
		Short: "Count events",
		RunE:  runEventCount,
	}
	cmd.Flags().String("event", "", "Event name to count (required)")
	cmd.Flags().String("since", "", "Start of time range (required, e.g. 7d, 2026-04-01)")
	cmd.Flags().String("until", "", "End of time range (defaults to now)")
	cmd.Flags().String("group-by", "", "Group results by time period (day, week, hour)")
	cmd.Flags().Bool("total", false, "Show total count")
	cmd.Flags().Bool("json", false, "Output as JSON")
	return cmd
}

func runEventCount(cmd *cobra.Command, args []string) error {
	eventName, _ := cmd.Flags().GetString("event")
	if eventName == "" {
		return fmt.Errorf("--event is required")
	}

	groupBy, _ := cmd.Flags().GetString("group-by")
	showTotal, _ := cmd.Flags().GetBool("total")

	if groupBy == "" && !showTotal {
		return fmt.Errorf("specify --group-by, --total, or both")
	}

	if groupBy != "" {
		if err := validateGroupBy(groupBy); err != nil {
			return err
		}
	}

	tr, err := parseTimeRange(cmd)
	if err != nil {
		return err
	}

	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	asJSON, _ := cmd.Flags().GetBool("json")

	sinceUTC := tr.since.UTC().Format(time.RFC3339)
	untilUTC := tr.until.UTC().Format(time.RFC3339)

	if groupBy != "" {
		return runGroupedCount(cmd, c, eventName, sinceUTC, untilUTC, groupBy, showTotal, asJSON)
	}

	return runTotalCount(cmd, c, eventName, sinceUTC, untilUTC, asJSON)
}

func runTotalCount(cmd *cobra.Command, c *client.Client, event, since, until string, asJSON bool) error {
	query := fmt.Sprintf(
		"SELECT count() FROM events WHERE event = %s AND timestamp >= toDateTime(%s) AND timestamp <= toDateTime(%s)",
		hogQLString(event), hogQLString(since), hogQLString(until),
	)

	resp, err := c.CountEvents(client.CountEventsOptions{
		Query: query,
	})
	if err != nil {
		return err
	}

	count, err := toInt64(resp.Results)
	if err != nil {
		return err
	}

	if asJSON {
		return output.PrintJSON(cmd.OutOrStdout(), map[string]int64{"count": count})
	}

	output.PrintCountTotal(cmd.OutOrStdout(), count)
	return nil
}

func runGroupedCount(cmd *cobra.Command, c *client.Client, event, since, until, groupBy string, showTotal, asJSON bool) error {
	truncFn := dateTruncFunction(groupBy)
	query := fmt.Sprintf(
		"SELECT %s AS period, count() AS count FROM events WHERE event = %s AND timestamp >= toDateTime(%s) AND timestamp <= toDateTime(%s) GROUP BY period ORDER BY period ASC",
		truncFn, hogQLString(event), hogQLString(since), hogQLString(until),
	)

	resp, err := c.CountEvents(client.CountEventsOptions{
		Query: query,
	})
	if err != nil {
		return err
	}

	rows, err := toCountRows(resp.Results)
	if err != nil {
		return err
	}

	if asJSON {
		result := groupedCountOutput{Rows: rows}
		if showTotal {
			total := sumCounts(rows)
			result.Total = &total
		}
		return output.PrintJSON(cmd.OutOrStdout(), result)
	}

	output.PrintCountTable(cmd.OutOrStdout(), rows, showTotal)
	return nil
}

type groupedCountOutput struct {
	Rows  []output.CountRow `json:"rows"`
	Total *int64            `json:"total,omitempty"`
}

func validateGroupBy(value string) error {
	switch value {
	case "hour", "day", "week":
		return nil
	default:
		return fmt.Errorf("unsupported --group-by value %q: use day, week, or hour", value)
	}
}

func dateTruncFunction(groupBy string) string {
	switch groupBy {
	case "hour":
		return "toStartOfHour(timestamp)"
	case "week":
		return "toStartOfWeek(timestamp)"
	default:
		return "toDate(timestamp)"
	}
}

// toInt64 extracts a single count value from a query result.
// JSON unmarshals numbers as float64; int64 is handled as a fallback.
func toInt64(results [][]any) (int64, error) {
	if len(results) == 0 || len(results[0]) == 0 {
		return 0, nil
	}
	switch v := results[0][0].(type) {
	case float64:
		return int64(v), nil
	case int64:
		return v, nil
	default:
		return 0, fmt.Errorf("unexpected count type %T: %v", results[0][0], results[0][0])
	}
}

// toCountRows parses grouped query results into CountRow slices.
// Each result row is expected to have [period, count].
func toCountRows(results [][]any) ([]output.CountRow, error) {
	var rows []output.CountRow
	for _, r := range results {
		if len(r) < 2 {
			return nil, fmt.Errorf("unexpected query result row with %d columns, expected 2", len(r))
		}
		period := fmt.Sprintf("%v", r[0])
		switch v := r[1].(type) {
		case float64:
			rows = append(rows, output.CountRow{Period: period, Count: int64(v)})
		case int64:
			rows = append(rows, output.CountRow{Period: period, Count: v})
		default:
			return nil, fmt.Errorf("unexpected count type %T: %v", r[1], r[1])
		}
	}
	return rows, nil
}

// hogQLString escapes a string value for safe use in a HogQL query literal.
func hogQLString(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

func sumCounts(rows []output.CountRow) int64 {
	var total int64
	for _, r := range rows {
		total += r.Count
	}
	return total
}
