Feature: Technical Specifications
  Technical implementation details for the PostHog CLI

  @technical
  Scenario: Go module structure
    Given a new Go module
    When the project is initialized
    Then it has cmd/ and internal/ directories
    And internal/ contains client/, output/, and config/ packages
    And it uses cobra for CLI subcommand parsing
    And it uses gopkg.in/yaml.v3 for config file parsing
    And it targets Go 1.26
    And it is installable via go install

  @technical
  Scenario: HTTP client sends correct auth headers
    Given a configured API key
    When the client makes a request to the PostHog API
    Then it sends an Authorization header with "Bearer <api_key>"
    And it sends a Content-Type header with "application/json" on write requests
    And it sends a User-Agent header identifying the CLI name and version

  @technical
  Scenario: HTTP client paginates using offset
    Given the PostHog API returns paginated results with count, next, and results fields
    When the client fetches a list endpoint
    Then it increments the offset parameter until all results are fetched
    And it combines results from all pages into a single slice

  @technical
  Scenario: HTTP client respects limit flag
    Given the user specified a limit of N results
    When the client fetches a list endpoint
    Then it stops fetching pages once N results are collected
    And it returns at most N results

  @technical
  Scenario: HTTP client retries on 429
    Given the PostHog API returns HTTP 429 with a Retry-After header
    When the client receives the response
    Then it waits for the duration specified in Retry-After
    And it logs the retry attempt to stderr
    And it retries the request up to 3 times
    And it returns an error if all retries are exhausted

  @technical
  Scenario: Feature flags list endpoint
    Given a valid API key and project ID
    When the client calls ListFeatureFlags
    Then it sends GET to /api/projects/{project_id}/feature_flags/
    And it supports query parameters: limit, offset, search, active

  @technical
  Scenario: Feature flags get endpoint
    Given a valid API key, project ID, and a flag key
    When the client calls GetFeatureFlag
    Then it lists flags with search={key} and finds the matching flag by exact key
    And returns the full flag object

  @technical
  Scenario: Feature flags create endpoint
    Given a valid API key and project ID
    When the client calls CreateFeatureFlag
    Then it sends POST to /api/projects/{project_id}/feature_flags/
    And the request body contains key, name, active, and filters fields
    And filters.groups is an array with one condition group

  @technical
  Scenario: Feature flags update endpoint
    Given a valid API key, project ID, and a flag ID
    When the client calls UpdateFeatureFlag
    Then it sends PATCH to /api/projects/{project_id}/feature_flags/{id}/
    And the request body contains only the fields being updated

  @technical
  Scenario: Feature flags delete endpoint
    Given a valid API key, project ID, and a flag ID
    When the client calls DeleteFeatureFlag
    Then it sends DELETE to /api/projects/{project_id}/feature_flags/{id}/

  @technical
  Scenario: Condition group structure for create
    Given the user creates a flag with filters and rollout percentage
    When the request body is constructed
    Then filters.groups contains one object with rollout_percentage and properties array
    And each property has key, value, operator, and type fields
    And the type field is "person" for person property filters

  @technical
  Scenario: Multi-rule detection for update safety
    Given the client fetches a flag before updating
    When the flag's filters.groups array has more than one element
    And the update includes rollout or filter changes
    Then the client returns an error without making the PATCH request
    And the error message names the flag and directs the user to the web UI

  @technical
  Scenario: Flag key resolution to numeric ID
    Given the user provides a flag key (not numeric ID)
    When the client needs the numeric ID for update/delete/toggle
    Then it lists flags with search={key} and finds the exact match
    And uses the numeric id field from the matching flag

  @technical
  Scenario: Filter CLI syntax parsing
    Given the user passes --filter "email icontains @example.com"
    When the CLI parses the filter flag
    Then it extracts key="email", operator="icontains", value="@example.com"
    And value is everything after the second token to support values with spaces

  @technical
  Scenario: Supported filter operators
    Given the user specifies a filter operator
    When the CLI validates it
    Then it accepts: exact, is_not, icontains, not_icontains, regex, not_regex, gt, lt, gte, lte, is_set, is_not_set
    And it rejects unknown operators with a clear error listing valid ones

  @technical
  Scenario: is_set and is_not_set operators require no value
    Given the user passes --filter "email is_set"
    When the CLI parses the filter flag
    Then it extracts key="email", operator="is_set" with no value
    And the API request omits the value field for these operators

  @technical
  Scenario: Multiple filters combine as AND
    Given the user passes multiple --filter flags on a create or update command
    When the request body is constructed
    Then all filters are included in the same condition group's properties array
    And PostHog evaluates them as AND conditions

  @technical
  Scenario: Flag key validation
    Given the user provides a flag key for creation
    When the CLI validates the key
    Then it accepts lowercase alphanumeric characters, hyphens, and underscores
    And it rejects keys with other characters with a clear error

  @technical
  Scenario: Table output formatting for flag list
    Given a list of feature flags
    When rendered as a table
    Then columns are: Key, Description, Active, Rollout %, Filters, Created
    And active shows Yes/No
    And rollout shows the percentage or "multiple groups" for multi-rule flags
    And filters shows a summary or count
    And columns are aligned with tabwriter

  @technical
  Scenario: JSON output formatting
    Given a list of feature flags
    When rendered as JSON
    Then the output is the full API response data as indented JSON
    And it is written to stdout

  @technical
  Scenario: Token resolution order
    Given both an environment variable and config file contain API keys
    When the config package resolves the key
    Then CLI flags take highest precedence
    And the environment variable takes precedence over the config file

  @technical
  Scenario: Config file location
    Given the user has created a config file
    When the config package looks for it
    Then it checks ~/.config/posthog-cli/config.yaml
    And the file contains api_key, project_id, and optional host fields

  @technical
  Scenario: Config file has restricted permissions
    Given the CLI creates or reads a config file
    When the config file is written
    Then its file permissions are set to 0600
    And the CLI warns to stderr if an existing config file has permissions more open than 0600

  @technical
  Scenario: Init command validates API key
    Given the user runs the init command
    When they provide an API key
    Then the CLI calls GET /api/projects/ with that key
    And if valid, displays available projects for selection
    And if invalid, shows an error and re-prompts

  @technical
  Scenario: Init command refuses to overwrite without force
    Given a config file already exists
    When the user runs the init command without a force flag
    Then the CLI refuses and suggests using the force flag

  @technical
  Scenario: Default host is PostHog Cloud US
    Given no host is configured
    When the client constructs API URLs
    Then it uses https://us.i.posthog.com as the base URL

  @technical
  Scenario: Errors go to stderr
    Given any error occurs during execution
    When the CLI reports the error
    Then the error message is written to stderr
    And the exit code is 1

  @technical
  Scenario: HTTP client enforces request timeouts
    Given the client makes a request to the PostHog API
    When the request takes longer than 30 seconds
    Then the client cancels the request
    And returns a timeout error

  @technical
  Scenario: Unknown JSON fields are ignored
    Given the PostHog API returns fields not present in the Go structs
    When the client deserializes the response
    Then unknown fields are silently ignored
    And known fields are correctly populated

  @technical
  Scenario: Delete confirmation in non-TTY environment
    Given the CLI is running in a non-interactive environment (piped, CI)
    When the user runs delete without the yes flag
    Then the CLI exits with an error directing the user to pass the yes flag
    And does not attempt to read interactive input
