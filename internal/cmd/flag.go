package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tommymorgan/posthog-cli/internal/client"
	"github.com/tommymorgan/posthog-cli/internal/config"
	"github.com/tommymorgan/posthog-cli/internal/output"
)

func newFlagCmd() *cobra.Command {
	flagCmd := &cobra.Command{
		Use:   "flag",
		Short: "Manage feature flags",
		Long:  "Create, list, update, toggle, and delete PostHog feature flags.",
	}

	flagCmd.AddCommand(newFlagListCmd())
	flagCmd.AddCommand(newFlagGetCmd())
	flagCmd.AddCommand(newFlagCreateCmd())
	flagCmd.AddCommand(newFlagUpdateCmd())
	flagCmd.AddCommand(newFlagToggleCmd())
	flagCmd.AddCommand(newFlagDeleteCmd())

	return flagCmd
}

func newClientFromCmd(cmd *cobra.Command) (*client.Client, error) {
	apiKey, _ := cmd.Flags().GetString("api-key")
	projectID, _ := cmd.Flags().GetString("project-id")
	host, _ := cmd.Flags().GetString("host")

	cfg, warnings, err := config.Load(config.Overrides{
		APIKey:    apiKey,
		ProjectID: projectID,
		Host:      host,
	})
	if err != nil {
		return nil, err
	}

	for _, w := range warnings {
		fmt.Fprintln(cmd.ErrOrStderr(), "Warning:", w)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	c := client.New(cfg.Host, cfg.APIKey, cfg.ProjectID)
	c.SetOnRetry(func(attempt int, wait time.Duration) {
		fmt.Fprintf(cmd.ErrOrStderr(), "Rate limited, retrying (%d/3) after %s...\n", attempt, wait)
	})
	return c, nil
}

func newFlagListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List feature flags",
		RunE:  runFlagList,
	}
	cmd.Flags().Int("limit", 0, "Maximum number of flags to return")
	cmd.Flags().String("search", "", "Search by flag key or description")
	cmd.Flags().Bool("json", false, "Output as JSON")
	return cmd
}

func runFlagList(cmd *cobra.Command, args []string) error {
	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	limit, _ := cmd.Flags().GetInt("limit")
	search, _ := cmd.Flags().GetString("search")
	asJSON, _ := cmd.Flags().GetBool("json")

	flags, err := c.ListFeatureFlags(client.ListOptions{
		Limit:  limit,
		Search: search,
	})
	if err != nil {
		return err
	}

	if asJSON {
		return output.PrintJSON(cmd.OutOrStdout(), flags)
	}

	output.PrintFlagTable(cmd.OutOrStdout(), flags)
	return nil
}

func newFlagGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a feature flag by key",
		Args:  cobra.ExactArgs(1),
		RunE:  runFlagGet,
	}
	cmd.Flags().Bool("json", false, "Output as JSON")
	return cmd
}

func runFlagGet(cmd *cobra.Command, args []string) error {
	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	asJSON, _ := cmd.Flags().GetBool("json")

	flag, err := c.GetFeatureFlag(args[0])
	if err != nil {
		return err
	}

	if asJSON {
		return output.PrintJSON(cmd.OutOrStdout(), flag)
	}

	output.PrintFlagDetail(cmd.OutOrStdout(), flag)
	return nil
}

func newFlagCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <key>",
		Short: "Create a boolean feature flag",
		Args:  cobra.ExactArgs(1),
		RunE:  runFlagCreate,
	}
	cmd.Flags().String("description", "", "Flag description")
	cmd.Flags().Int("rollout", 100, "Rollout percentage (0-100)")
	cmd.Flags().StringArray("filter", nil, `Property filter in "key operator value" format`)
	cmd.Flags().Bool("active", false, "Activate the flag immediately")
	return cmd
}

func runFlagCreate(cmd *cobra.Command, args []string) error {
	key := args[0]
	if err := ValidateFlagKey(key); err != nil {
		return err
	}

	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	description, _ := cmd.Flags().GetString("description")
	rollout, _ := cmd.Flags().GetInt("rollout")
	rawFilters, _ := cmd.Flags().GetStringArray("filter")
	active, _ := cmd.Flags().GetBool("active")

	if rollout < 0 || rollout > 100 {
		return fmt.Errorf("rollout percentage must be between 0 and 100")
	}

	filters, err := ParseFilters(rawFilters)
	if err != nil {
		return err
	}

	rolloutPct := float64(rollout)
	group := client.ConditionGroup{
		RolloutPercentage: &rolloutPct,
		Properties:        filters,
	}

	req := client.CreateFlagRequest{
		Key:    key,
		Name:   description,
		Active: active,
		Filters: client.FeatureFlagFilters{
			Groups: []client.ConditionGroup{group},
		},
	}

	flag, err := c.CreateFeatureFlag(req)
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Created feature flag %q (ID: %d)\n", flag.Key, flag.ID)
	return nil
}

func newFlagUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <key>",
		Short: "Update a feature flag",
		Args:  cobra.ExactArgs(1),
		RunE:  runFlagUpdate,
	}
	cmd.Flags().Int("rollout", -1, "Rollout percentage (0-100)")
	cmd.Flags().StringArray("filter", nil, `Property filter in "key operator value" format`)
	cmd.Flags().Bool("active", false, "Set flag to active")
	cmd.Flags().Bool("inactive", false, "Set flag to inactive")
	cmd.MarkFlagsMutuallyExclusive("active", "inactive")
	return cmd
}

func runFlagUpdate(cmd *cobra.Command, args []string) error {
	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	flag, err := c.GetFeatureFlag(args[0])
	if err != nil {
		return err
	}

	rollout, _ := cmd.Flags().GetInt("rollout")
	rawFilters, _ := cmd.Flags().GetStringArray("filter")
	setActive, _ := cmd.Flags().GetBool("active")
	setInactive, _ := cmd.Flags().GetBool("inactive")

	rolloutChanged := cmd.Flags().Changed("rollout")
	filtersChanged := cmd.Flags().Changed("filter")

	if (rolloutChanged || filtersChanged) && len(flag.Filters.Groups) > 1 {
		return fmt.Errorf("flag %q has %d rollout groups — use the PostHog web UI to modify rollout rules",
			flag.Key, len(flag.Filters.Groups))
	}

	updates := make(map[string]any)

	if setActive {
		updates["active"] = true
	}
	if setInactive {
		updates["active"] = false
	}

	if rolloutChanged || filtersChanged {
		if rolloutChanged && (rollout < 0 || rollout > 100) {
			return fmt.Errorf("rollout percentage must be between 0 and 100")
		}

		group := client.ConditionGroup{}

		if len(flag.Filters.Groups) == 1 {
			group = flag.Filters.Groups[0]
		}

		if rolloutChanged {
			pct := float64(rollout)
			group.RolloutPercentage = &pct
		}

		if filtersChanged {
			filters, err := ParseFilters(rawFilters)
			if err != nil {
				return err
			}
			group.Properties = filters
		}

		updates["filters"] = client.FeatureFlagFilters{
			Groups: []client.ConditionGroup{group},
		}
	}

	if len(updates) == 0 {
		return fmt.Errorf("no updates specified")
	}

	updated, err := c.UpdateFeatureFlag(flag.ID, updates)
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Updated feature flag %q\n", updated.Key)
	return nil
}

func newFlagToggleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "toggle <key>",
		Short: "Toggle a feature flag on or off",
		Args:  cobra.ExactArgs(1),
		RunE:  runFlagToggle,
	}
}

func runFlagToggle(cmd *cobra.Command, args []string) error {
	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	flag, err := c.GetFeatureFlag(args[0])
	if err != nil {
		return err
	}

	newActive := !flag.Active
	updates := map[string]any{
		"active": newActive,
	}

	_, err = c.UpdateFeatureFlag(flag.ID, updates)
	if err != nil {
		return err
	}

	state := "off"
	if newActive {
		state = "on"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Toggled feature flag %q %s\n", flag.Key, state)
	return nil
}

func newFlagDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <key>",
		Short: "Delete a feature flag",
		Args:  cobra.ExactArgs(1),
		RunE:  runFlagDelete,
	}
	cmd.Flags().Bool("yes", false, "Skip confirmation prompt")
	return cmd
}

func runFlagDelete(cmd *cobra.Command, args []string) error {
	c, err := newClientFromCmd(cmd)
	if err != nil {
		return err
	}

	flag, err := c.GetFeatureFlag(args[0])
	if err != nil {
		return err
	}

	skipConfirm, _ := cmd.Flags().GetBool("yes")
	if !skipConfirm {
		if !isTerminalFunc() {
			return fmt.Errorf("cannot prompt for confirmation in non-interactive mode, use --yes to confirm deletion of flag %q", flag.Key)
		}

		fmt.Fprintf(cmd.ErrOrStderr(), "Delete feature flag %q? [y/N] ", flag.Key)
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Fprintln(cmd.OutOrStdout(), "Cancelled.")
			return nil
		}
	}

	if err := c.DeleteFeatureFlag(flag.ID); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Deleted feature flag %q\n", flag.Key)
	return nil
}

var defaultIsTerminal = func() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

var isTerminalFunc = defaultIsTerminal

func SetIsTerminalFunc(fn func() bool) {
	if fn == nil {
		isTerminalFunc = defaultIsTerminal
	} else {
		isTerminalFunc = fn
	}
}
