package cmd

import (
	"github.com/spf13/cobra"
)

var version = "dev"

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "posthog",
		Short: "PostHog CLI for managing feature flags",
		Long:  "A command-line interface for managing PostHog feature flags.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().String("api-key", "", "PostHog personal API key")
	rootCmd.PersistentFlags().String("project-id", "", "PostHog project ID")
	rootCmd.PersistentFlags().String("host", "", "PostHog API host")

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newFlagCmd())
	rootCmd.AddCommand(newInitCmd())

	return rootCmd
}

func Execute() error {
	return NewRootCmd().Execute()
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CLI version",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println(version)
		},
	}
}
