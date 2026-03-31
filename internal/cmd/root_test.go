package cmd_test

import (
	"bytes"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/cmd"
)

func TestVersionCommandOutputsVersion(t *testing.T) {
	rootCmd := cmd.NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := buf.String()
	if got == "" {
		t.Fatal("expected version output, got empty string")
	}
}

func TestHelpShowsFlagSubcommand(t *testing.T) {
	rootCmd := cmd.NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"--help"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := buf.String()
	if !bytes.Contains([]byte(got), []byte("flag")) {
		t.Errorf("expected help to mention 'flag' subcommand, got:\n%s", got)
	}
}

func TestFlagSubcommandShowsVerbs(t *testing.T) {
	rootCmd := cmd.NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"flag", "--help"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := buf.String()
	for _, verb := range []string{"list", "get", "create", "update", "toggle", "delete"} {
		if !bytes.Contains([]byte(got), []byte(verb)) {
			t.Errorf("expected flag help to mention '%s', got:\n%s", verb, got)
		}
	}
}

func TestRootCommandHasPersistentFlags(t *testing.T) {
	rootCmd := cmd.NewRootCmd()

	for _, flagName := range []string{"api-key", "project-id", "host"} {
		f := rootCmd.PersistentFlags().Lookup(flagName)
		if f == nil {
			t.Errorf("expected persistent flag '--%s' to exist", flagName)
		}
	}
}
