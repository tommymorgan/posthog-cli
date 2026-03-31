Feature: CLI Configuration and Authentication
  As a PostHog CLI user
  I want flexible authentication and configuration options
  So that I can use the CLI in different environments

  @user
  Scenario: Initialize configuration interactively
    Given the user has not configured the CLI
    When they run the init command
    Then the CLI prompts for their personal API key
    And validates the key by making a test API call
    And shows available projects for the user to select
    And writes the configuration to a config file

  @user
  Scenario: Authenticate via environment variable
    Given the user has set the POSTHOG_API_KEY environment variable
    When they run any CLI command
    Then the CLI authenticates using that key

  @user
  Scenario: Authenticate via config file
    Given the user has a config file with their API key
    And no environment variable is set
    When they run any CLI command
    Then the CLI authenticates using the config file key

  @user
  Scenario: See a helpful error when no API key is configured
    Given the user has no API key configured anywhere
    When they run any CLI command
    Then they see an error message explaining how to configure authentication
    And the CLI exits with a non-zero status code

  @user
  Scenario: See a clear error for API failures
    Given the user has a valid API key configured
    When the PostHog API returns an error
    Then the error message and HTTP status are printed to stderr
    And the CLI exits with a non-zero status code

  @user
  Scenario: Handle rate limiting gracefully
    Given the user has a valid API key configured
    When the PostHog API returns a rate limit response
    Then the CLI waits and retries automatically
    And if retries are exhausted, the CLI shows a clear error explaining rate limiting
    And the CLI exits with a non-zero status code

  @user
  Scenario: Handle empty result sets
    Given the user has a valid API key configured
    When no flags match the query
    Then the CLI prints an empty table or empty JSON array
    And the CLI exits with a zero status code

  @user
  Scenario: Discover available commands via help
    Given the user has installed the CLI
    When they run the CLI with a help flag or no arguments
    Then they see a list of available commands with descriptions
    And each subcommand also supports a help flag showing its flags and usage

  @user
  Scenario: Check the CLI version
    Given the user has installed the CLI
    When they run the version command
    Then they see the CLI version number

  @user
  Scenario: Install the CLI
    Given the user has Go installed
    When they run go install for the CLI module
    Then the posthog binary is available in their PATH
