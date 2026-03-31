# Feature: PostHog CLI for Feature Flag Management

**Created**: 2026-03-31
**Goal**: Give users a CLI to create, view, edit, toggle, and delete boolean feature flags in PostHog, with property-based targeting and safe handling of complex flags.

## User Requirements

<!-- DONE -->
Scenario: List feature flags
  Given the user has a valid PostHog API key configured
  When they run the CLI to list feature flags
  Then they see a table of flags showing key, description, active status, rollout percentage, and creation date

Scenario: Search feature flags
  Given the user has a valid PostHog API key configured
  When they run the CLI to list feature flags with a search term
  Then they see only flags whose key or description matches the search term

Scenario: Get a single feature flag's details
  Given the user has a valid PostHog API key configured
  When they run the CLI to get a specific flag by key
  Then they see the full details of that flag including all rollout groups and property filters

Scenario: Create a simple boolean feature flag
  Given the user has a valid PostHog API key configured
  When they run the CLI to create a flag with a key
  Then a new boolean feature flag is created in PostHog
  And the flag defaults to inactive with 100% rollout and no property filters

Scenario: Create a feature flag with property filters
  Given the user has a valid PostHog API key configured
  When they run the CLI to create a flag with one or more property filters
  Then a new boolean feature flag is created with a single rollout group containing those filters
  And the filter properties, operators, and values match what was specified

Scenario: Create a feature flag with a custom rollout percentage
  Given the user has a valid PostHog API key configured
  When they run the CLI to create a flag with a rollout percentage
  Then the flag is created with a single rollout group at that percentage

Scenario: Toggle a feature flag on or off
  Given the user has a valid PostHog API key configured
  When they run the CLI to toggle a flag
  Then the flag's active state is flipped
  And the flag's rollout groups and property filters are not modified

Scenario: Update a single-rule flag's rollout percentage
  Given the user has a valid PostHog API key configured
  And the target flag has exactly one rollout group
  When they run the CLI to update the flag's rollout percentage
  Then only the rollout percentage is changed
  And all other flag settings remain unchanged

Scenario: Update a single-rule flag's property filters
  Given the user has a valid PostHog API key configured
  And the target flag has exactly one rollout group
  When they run the CLI to update the flag's property filters
  Then the property filters are replaced with the new ones
  And the rollout percentage remains unchanged

Scenario: Refuse to modify rollout rules on a multi-rule flag
  Given the user has a valid PostHog API key configured
  And the target flag has multiple rollout groups
  When they run the CLI to update the flag's rollout percentage or property filters
  Then the CLI refuses with a clear error message directing the user to the PostHog web UI
  And the flag is not modified

Scenario: Toggle a multi-rule flag safely
  Given the user has a valid PostHog API key configured
  And the target flag has multiple rollout groups
  When they run the CLI to toggle the flag
  Then the flag's active state is flipped
  And the rollout groups are not modified

Scenario: See a clear error when a flag key does not exist
  Given the user has a valid PostHog API key configured
  When they run a get, toggle, update, or delete command with a non-existent flag key
  Then they see an error message stating the flag key was not found
  And the CLI exits with a non-zero status code

Scenario: Delete a feature flag with confirmation
  Given the user has a valid PostHog API key configured
  When they run the CLI to delete a flag without a confirmation flag
  Then the CLI displays the flag key in the confirmation prompt
  And the flag is only deleted if the user confirms

Scenario: Delete a feature flag with skip-confirmation flag
  Given the user has a valid PostHog API key configured
  When they run the CLI to delete a flag with the yes flag
  Then the flag is deleted without prompting for confirmation

Scenario: Limit number of results
  Given the user has a valid PostHog API key configured
  When they run a list command with a limit flag
  Then at most that many results are returned

Scenario: Get machine-readable output
  Given the user has a valid PostHog API key configured
  When they run any list or get command with the JSON output flag
  Then the output is valid JSON written to stdout

Scenario: Initialize configuration interactively
  Given the user has not configured the CLI
  When they run the init command
  Then the CLI prompts for their personal API key
  And validates the key by making a test API call
  And shows available projects for the user to select
  And writes the configuration to a config file

Scenario: Authenticate via environment variable
  Given the user has set the POSTHOG_API_KEY environment variable
  When they run any CLI command
  Then the CLI authenticates using that key

Scenario: Authenticate via config file
  Given the user has a config file with their API key
  And no environment variable is set
  When they run any CLI command
  Then the CLI authenticates using the config file key

Scenario: See a helpful error when no API key is configured
  Given the user has no API key configured anywhere
  When they run any CLI command
  Then they see an error message explaining how to configure authentication
  And the CLI exits with a non-zero status code

Scenario: See a clear error for API failures
  Given the user has a valid API key configured
  When the PostHog API returns an error
  Then the error message and HTTP status are printed to stderr
  And the CLI exits with a non-zero status code

Scenario: Handle rate limiting gracefully
  Given the user has a valid API key configured
  When the PostHog API returns a rate limit response
  Then the CLI waits and retries automatically
  And if retries are exhausted, the CLI shows a clear error explaining rate limiting
  And the CLI exits with a non-zero status code

Scenario: Handle empty result sets
  Given the user has a valid API key configured
  When no flags match the query
  Then the CLI prints an empty table or empty JSON array
  And the CLI exits with a zero status code

Scenario: Discover available commands via help
  Given the user has installed the CLI
  When they run the CLI with a help flag or no arguments
  Then they see a list of available commands with descriptions
  And each subcommand also supports a help flag showing its flags and usage

Scenario: Check the CLI version
  Given the user has installed the CLI
  When they run the version command
  Then they see the CLI version number

Scenario: Install the CLI
  Given the user has Go installed
  When they run go install for the CLI module
  Then the posthog binary is available in their PATH

## Technical Specifications

<!-- DONE -->
Scenario: Go module structure
  Given a new Go module
  When the project is initialized
  Then it has cmd/ and internal/ directories
  And internal/ contains client/, output/, and config/ packages
  And it uses cobra for CLI subcommand parsing
  And it uses gopkg.in/yaml.v3 for config file parsing
  And it targets Go 1.26
  And it is installable via go install

Scenario: HTTP client sends correct auth headers
  Given a configured API key
  When the client makes a request to the PostHog API
  Then it sends an Authorization header with "Bearer <api_key>"
  And it sends a Content-Type header with "application/json" on write requests
  And it sends a User-Agent header identifying the CLI name and version

Scenario: HTTP client paginates using offset
  Given the PostHog API returns paginated results with count, next, and results fields
  When the client fetches a list endpoint
  Then it increments the offset parameter until all results are fetched
  And it combines results from all pages into a single slice

Scenario: HTTP client respects limit flag
  Given the user specified a limit of N results
  When the client fetches a list endpoint
  Then it stops fetching pages once N results are collected
  And it returns at most N results

Scenario: HTTP client retries on 429
  Given the PostHog API returns HTTP 429 with a Retry-After header
  When the client receives the response
  Then it waits for the duration specified in Retry-After
  And it logs the retry attempt to stderr
  And it retries the request up to 3 times
  And it returns an error if all retries are exhausted

Scenario: Feature flags list endpoint
  Given a valid API key and project ID
  When the client calls ListFeatureFlags
  Then it sends GET to /api/projects/{project_id}/feature_flags/
  And it supports query parameters: limit, offset, search, active

Scenario: Feature flags get endpoint
  Given a valid API key, project ID, and a flag key
  When the client calls GetFeatureFlag
  Then it lists flags with search={key} and finds the matching flag by exact key
  And returns the full flag object

Scenario: Feature flags create endpoint
  Given a valid API key and project ID
  When the client calls CreateFeatureFlag
  Then it sends POST to /api/projects/{project_id}/feature_flags/
  And the request body contains key, name, active, and filters fields
  And filters.groups is an array with one condition group

Scenario: Feature flags update endpoint
  Given a valid API key, project ID, and a flag ID
  When the client calls UpdateFeatureFlag
  Then it sends PATCH to /api/projects/{project_id}/feature_flags/{id}/
  And the request body contains only the fields being updated

Scenario: Feature flags delete endpoint
  Given a valid API key, project ID, and a flag ID
  When the client calls DeleteFeatureFlag
  Then it sends DELETE to /api/projects/{project_id}/feature_flags/{id}/

Scenario: Condition group structure for create
  Given the user creates a flag with filters and rollout percentage
  When the request body is constructed
  Then filters.groups contains one object with rollout_percentage and properties array
  And each property has key, value, operator, and type fields
  And the type field is "person" for person property filters

Scenario: Multi-rule detection for update safety
  Given the client fetches a flag before updating
  When the flag's filters.groups array has more than one element
  And the update includes rollout or filter changes
  Then the client returns an error without making the PATCH request
  And the error message names the flag and directs the user to the web UI

Scenario: Flag key resolution to numeric ID
  Given the user provides a flag key (not numeric ID)
  When the client needs the numeric ID for update/delete/toggle
  Then it lists flags with search={key} and finds the exact match
  And uses the numeric id field from the matching flag

Scenario: Filter CLI syntax parsing
  Given the user passes --filter "email icontains @example.com"
  When the CLI parses the filter flag
  Then it extracts key="email", operator="icontains", value="@example.com"
  And value is everything after the second token to support values with spaces

Scenario: Supported filter operators
  Given the user specifies a filter operator
  When the CLI validates it
  Then it accepts: exact, is_not, icontains, not_icontains, regex, not_regex, gt, lt, gte, lte, is_set, is_not_set
  And it rejects unknown operators with a clear error listing valid ones

Scenario: is_set and is_not_set operators require no value
  Given the user passes --filter "email is_set"
  When the CLI parses the filter flag
  Then it extracts key="email", operator="is_set" with no value
  And the API request omits the value field for these operators

Scenario: Multiple filters combine as AND
  Given the user passes multiple --filter flags on a create or update command
  When the request body is constructed
  Then all filters are included in the same condition group's properties array
  And PostHog evaluates them as AND conditions

Scenario: Flag key validation
  Given the user provides a flag key for creation
  When the CLI validates the key
  Then it accepts lowercase alphanumeric characters, hyphens, and underscores
  And it rejects keys with other characters with a clear error

Scenario: Table output formatting for flag list
  Given a list of feature flags
  When rendered as a table
  Then columns are: Key, Description, Active, Rollout %, Filters, Created
  And active shows Yes/No
  And rollout shows the percentage or "multiple groups" for multi-rule flags
  And filters shows a summary or count
  And columns are aligned with tabwriter

Scenario: JSON output formatting
  Given a list of feature flags
  When rendered as JSON
  Then the output is the full API response data as indented JSON
  And it is written to stdout

Scenario: Token resolution order
  Given both an environment variable and config file contain API keys
  When the config package resolves the key
  Then CLI flags take highest precedence
  And the environment variable takes precedence over the config file

Scenario: Config file location
  Given the user has created a config file
  When the config package looks for it
  Then it checks ~/.config/posthog-cli/config.yaml
  And the file contains api_key, project_id, and optional host fields

Scenario: Config file has restricted permissions
  Given the CLI creates or reads a config file
  When the config file is written
  Then its file permissions are set to 0600
  And the CLI warns to stderr if an existing config file has permissions more open than 0600

Scenario: Init command validates API key
  Given the user runs the init command
  When they provide an API key
  Then the CLI calls GET /api/projects/ with that key
  And if valid, displays available projects for selection
  And if invalid, shows an error and re-prompts

Scenario: Init command refuses to overwrite without force
  Given a config file already exists
  When the user runs the init command without a force flag
  Then the CLI refuses and suggests using the force flag

Scenario: Default host is PostHog Cloud US
  Given no host is configured
  When the client constructs API URLs
  Then it uses https://us.i.posthog.com as the base URL

Scenario: Errors go to stderr
  Given any error occurs during execution
  When the CLI reports the error
  Then the error message is written to stderr
  And the exit code is 1

Scenario: HTTP client enforces request timeouts
  Given the client makes a request to the PostHog API
  When the request takes longer than 30 seconds
  Then the client cancels the request
  And returns a timeout error

Scenario: Unknown JSON fields are ignored
  Given the PostHog API returns fields not present in the Go structs
  When the client deserializes the response
  Then unknown fields are silently ignored
  And known fields are correctly populated

Scenario: Delete confirmation in non-TTY environment
  Given the CLI is running in a non-interactive environment (piped, CI)
  When the user runs delete without the yes flag
  Then the CLI exits with an error directing the user to pass the yes flag
  And does not attempt to read interactive input

## Affected Documentation

No existing documentation is affected by these changes (greenfield project).

## Notes

- **API auth**: PostHog uses `Bearer` token auth via personal API keys. Keys are scoped with permissions like `feature_flag:read` and `feature_flag:write`.
- **Flag lookup by key**: The PostHog API uses numeric IDs for individual flag endpoints, but users think in flag keys. The CLI resolves keys to IDs via the list endpoint with `search` parameter, then exact-matches on the `key` field.
- **Offset-based pagination**: The list endpoint uses `limit` and `offset` query parameters, returning `count`, `next`, `previous`, and `results` fields.
- **Filter structure**: Each flag has `filters.groups` — an array of condition groups. Each group has `properties` (array of property filters) and `rollout_percentage`. For person property filters, `type` must be `"person"`.
- **Supported operators**: `exact`, `is_not`, `icontains`, `not_icontains`, `regex`, `not_regex`, `gt`, `lt`, `gte`, `lte`, `is_set`, `is_not_set` (plus date and semver variants we skip in v1).
- **Multi-rule safety**: The CLI refuses to modify rollout/filter settings on flags with multiple groups, preventing accidental destruction of complex targeting rules created in the web UI. Toggle (active/inactive) is always safe.
- **The `name` field**: In PostHog's API, the `name` field actually stores the flag's description (not its display name). The `key` field is the primary identifier. The CLI uses `--description` for this field to avoid confusion.
- **Design for expansion**: The subcommand structure (`posthog <resource> <verb>`) scales to cohorts, experiments, and other PostHog resources in future iterations.
