Feature: Feature Flag Management
  As a PostHog user
  I want to manage feature flags from the command line
  So that I can quickly create, view, edit, and toggle flags without opening the web UI

  @user
  Scenario: List feature flags
    Given the user has a valid PostHog API key configured
    When they run the CLI to list feature flags
    Then they see a table of flags showing key, description, active status, rollout percentage, and creation date

  @user
  Scenario: Search feature flags
    Given the user has a valid PostHog API key configured
    When they run the CLI to list feature flags with a search term
    Then they see only flags whose key or description matches the search term

  @user
  Scenario: Get a single feature flag's details
    Given the user has a valid PostHog API key configured
    When they run the CLI to get a specific flag by key
    Then they see the full details of that flag including all rollout groups and property filters

  @user
  Scenario: Create a simple boolean feature flag
    Given the user has a valid PostHog API key configured
    When they run the CLI to create a flag with a key
    Then a new boolean feature flag is created in PostHog
    And the flag defaults to inactive with 100% rollout and no property filters

  @user
  Scenario: Create a feature flag with property filters
    Given the user has a valid PostHog API key configured
    When they run the CLI to create a flag with one or more property filters
    Then a new boolean feature flag is created with a single rollout group containing those filters
    And the filter properties, operators, and values match what was specified

  @user
  Scenario: Create a feature flag with a custom rollout percentage
    Given the user has a valid PostHog API key configured
    When they run the CLI to create a flag with a rollout percentage
    Then the flag is created with a single rollout group at that percentage

  @user
  Scenario: Toggle a feature flag on or off
    Given the user has a valid PostHog API key configured
    When they run the CLI to toggle a flag
    Then the flag's active state is flipped
    And the flag's rollout groups and property filters are not modified

  @user
  Scenario: Update a single-rule flag's rollout percentage
    Given the user has a valid PostHog API key configured
    And the target flag has exactly one rollout group
    When they run the CLI to update the flag's rollout percentage
    Then only the rollout percentage is changed
    And all other flag settings remain unchanged

  @user
  Scenario: Update a single-rule flag's property filters
    Given the user has a valid PostHog API key configured
    And the target flag has exactly one rollout group
    When they run the CLI to update the flag's property filters
    Then the property filters are replaced with the new ones
    And the rollout percentage remains unchanged

  @user
  Scenario: Refuse to modify rollout rules on a multi-rule flag
    Given the user has a valid PostHog API key configured
    And the target flag has multiple rollout groups
    When they run the CLI to update the flag's rollout percentage or property filters
    Then the CLI refuses with a clear error message directing the user to the PostHog web UI
    And the flag is not modified

  @user
  Scenario: Toggle a multi-rule flag safely
    Given the user has a valid PostHog API key configured
    And the target flag has multiple rollout groups
    When they run the CLI to toggle the flag
    Then the flag's active state is flipped
    And the rollout groups are not modified

  @user
  Scenario: See a clear error when a flag key does not exist
    Given the user has a valid PostHog API key configured
    When they run a get, toggle, update, or delete command with a non-existent flag key
    Then they see an error message stating the flag key was not found
    And the CLI exits with a non-zero status code

  @user
  Scenario: Delete a feature flag with confirmation
    Given the user has a valid PostHog API key configured
    When they run the CLI to delete a flag without a confirmation flag
    Then the CLI displays the flag key in the confirmation prompt
    And the flag is only deleted if the user confirms

  @user
  Scenario: Delete a feature flag with skip-confirmation flag
    Given the user has a valid PostHog API key configured
    When they run the CLI to delete a flag with the yes flag
    Then the flag is deleted without prompting for confirmation

  @user
  Scenario: Limit number of results
    Given the user has a valid PostHog API key configured
    When they run a list command with a limit flag
    Then at most that many results are returned

  @user
  Scenario: Get machine-readable output
    Given the user has a valid PostHog API key configured
    When they run any list or get command with the JSON output flag
    Then the output is valid JSON written to stdout
