package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tommymorgan/posthog-cli/internal/client"
	"github.com/tommymorgan/posthog-cli/internal/config"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize PostHog CLI configuration",
		Long:  "Set up API key and project ID for the PostHog CLI.",
		RunE:  runInit,
	}
	cmd.Flags().Bool("force", false, "Overwrite existing configuration")
	return cmd
}

func runInit(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")

	if config.Exists() && !force {
		return fmt.Errorf("configuration already exists at %s, use --force to overwrite", config.ConfigFilePath())
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Fprint(cmd.ErrOrStderr(), "Enter your PostHog personal API key: ")
	apiKey, _ := reader.ReadString('\n')
	apiKey = strings.TrimSpace(apiKey)

	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	host, _ := cmd.Flags().GetString("host")
	if host == "" {
		host = config.DefaultHost
	}

	c := client.New(host, apiKey, "")
	projects, err := c.ListProjects()
	if err != nil {
		return fmt.Errorf("invalid API key: %w", err)
	}

	if len(projects) == 0 {
		return fmt.Errorf("no projects found for this API key")
	}

	var projectID string
	if len(projects) == 1 {
		projectID = fmt.Sprintf("%d", projects[0].ID)
		fmt.Fprintf(cmd.ErrOrStderr(), "Using project: %s (ID: %s)\n", projects[0].Name, projectID)
	} else {
		fmt.Fprintln(cmd.ErrOrStderr(), "\nAvailable projects:")
		for i, p := range projects {
			fmt.Fprintf(cmd.ErrOrStderr(), "  %d. %s (ID: %d)\n", i+1, p.Name, p.ID)
		}
		fmt.Fprint(cmd.ErrOrStderr(), "\nSelect a project number: ")
		selection, _ := reader.ReadString('\n')
		selection = strings.TrimSpace(selection)

		idx := 0
		fmt.Sscanf(selection, "%d", &idx)
		if idx < 1 || idx > len(projects) {
			return fmt.Errorf("invalid selection")
		}
		projectID = fmt.Sprintf("%d", projects[idx-1].ID)
	}

	cfg := &config.Config{
		APIKey:    apiKey,
		ProjectID: projectID,
		Host:      host,
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Configuration saved to %s\n", config.ConfigFilePath())
	return nil
}
