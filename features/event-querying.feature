Feature: Event Querying
  As a PostHog user
  I want to query events from the command line
  So that I can answer questions like "how many profiles were created this week?" without opening the web UI

  @user
  Scenario: List events by name
    Given the user has a valid PostHog API key configured
    When they run the CLI to list events with an event name and a since value
    Then they see a table of events showing timestamp, event name, and person identifier
    And events are ordered most recent first

  @user
  Scenario: List events with property details
    Given the user has a valid PostHog API key configured
    When they run the event list command with an event name, a since value, and the verbose flag
    Then each event row also shows its properties as key-value pairs

  @user
  Scenario: List events for a specific person
    Given the user has a valid PostHog API key configured
    When they run the event list command with a person filter and a since value
    Then only events from that person are shown

  @user
  Scenario: Limit number of event results
    Given the user has a valid PostHog API key configured
    When they run the event list command with an event name, a since value, and a limit flag
    Then at most that many events are returned

  @user
  Scenario: Count events with a total
    Given the user has a valid PostHog API key configured
    When they run the event count command with an event name, a since value, and the total flag
    Then they see a single number representing the total count

  @user
  Scenario: Count events grouped by time period
    Given the user has a valid PostHog API key configured
    When they run the event count command with an event name, a since value, and a group-by flag
    Then they see a table with one row per time bucket showing the period and its count

  @user
  Scenario: Count events grouped by time period with a total
    Given the user has a valid PostHog API key configured
    When they run the event count command with both group-by and total flags
    Then they see a table with one row per time bucket and its count
    And a total row at the bottom

  @user
  Scenario: See an error when count has neither group-by nor total
    Given the user has a valid PostHog API key configured
    When they run the event count command without group-by or total flags
    Then they see an error with a usage hint explaining they must specify group-by, total, or both

  @user
  Scenario: Specify a time range with since and until
    Given the user has a valid PostHog API key configured
    When they run an event command with both since and until values
    Then only events within that time range are returned

  @user
  Scenario: See an error when since is missing
    Given the user has a valid PostHog API key configured
    When they run an event command without the since flag
    Then they see an error explaining that since is required

  @user
  Scenario: Use relative durations for time ranges
    Given the user has a valid PostHog API key configured
    When they run an event command with a relative since value like 7d
    Then the time range starts from 7 days before now

  @user
  Scenario: Use absolute dates for time ranges
    Given the user has a valid PostHog API key configured
    When they run an event command with an absolute since value like 2026-04-01
    Then the time range starts from that date in the user's local timezone

  @user
  Scenario: See no events found message for empty results
    Given the user has a valid PostHog API key configured
    When they run an event list command and no events match
    Then they see a message indicating no events were found
    And the CLI exits with a zero status code

  @user
  Scenario: See zero count for empty results
    Given the user has a valid PostHog API key configured
    When they run an event count command and no events match
    Then the count displays as 0
    And the CLI exits with a zero status code

  @user
  Scenario: Get machine-readable event output
    Given the user has a valid PostHog API key configured
    When they run any event command with the JSON output flag
    Then the output is valid JSON written to stdout
    And no non-JSON text is written to stdout

  @user
  Scenario: Display timestamps in local timezone by default
    Given the user has a valid PostHog API key configured
    When they run an event list command
    Then timestamps are displayed in the user's local timezone

  @user
  Scenario: Display timestamps in UTC
    Given the user has a valid PostHog API key configured
    When they run an event list command with the UTC flag
    Then timestamps are displayed in UTC

  @technical
  Scenario: Events list endpoint
    Given a valid API key and project ID
    When the client calls ListEvents
    Then it sends GET to /api/projects/{project_id}/events/
    And it supports query parameters: event, after, before, person_id, limit
    And results are paginated using the next cursor from the response

  @technical
  Scenario: Events count uses HogQL query API
    Given a valid API key and project ID
    When the client calls CountEvents
    Then it sends POST to /api/projects/{project_id}/query/
    And the request body contains a HogQL SELECT query
    And the query uses parameterized values for event name and timestamps
    And the response contains rows of results

  @technical
  Scenario: HogQL query construction for total count
    Given the user requests a total count for a specific event
    When the HogQL query is constructed
    Then it produces a parameterized HogQL query: SELECT count() FROM events WHERE event = {event:String} AND timestamp >= {since:DateTime}
    And if until is specified, it adds AND timestamp <= {until:DateTime}

  @technical
  Scenario: HogQL query construction for grouped count
    Given the user requests a count grouped by day
    When the HogQL query is constructed
    Then it produces a query with GROUP BY using the appropriate date truncation function
    And results are ordered by the time bucket ascending

  @technical
  Scenario: HogQL query construction for grouped count with total
    Given the user requests both group-by and total
    When the count is executed
    Then the CLI runs the grouped query and computes the total by summing the group counts
    And displays both the breakdown and total row

  @technical
  Scenario: Duration parsing for relative values
    Given a relative duration string
    When parsed by the duration package
    Then "30m" resolves to 30 minutes before reference time
    And "24h" resolves to 24 hours before reference time
    And "7d" resolves to 7 days before reference time
    And "1w" resolves to 7 days before reference time
    And "30d" resolves to 30 days before reference time
    And month units are not supported and produce a clear error message

  @technical
  Scenario: Duration parsing for absolute values
    Given an absolute date or datetime string
    When parsed by the duration package
    Then "2026-04-01" resolves to midnight on that date in the local timezone
    And "2026-04-01T14:00:00" resolves to that time in the local timezone
    And "2026-04-01T14:00:00+02:00" resolves to that time in the specified timezone

  @technical
  Scenario: Duration validation rejects invalid input
    Given an invalid duration string
    When parsed by the duration package
    Then "7x" produces an error listing the valid formats
    And a since value after the until value produces an error explaining the range is invalid

  @technical
  Scenario: Event list table output formatting
    Given a list of events
    When rendered as a table
    Then columns are: Timestamp, Event, Person
    And columns are aligned with tabwriter
    And timestamps use the format "2006-01-02 15:04:05"

  @technical
  Scenario: Event list verbose table output formatting
    Given a list of events with properties
    When rendered as a verbose table
    Then columns are: Timestamp, Event, Person, Properties
    And properties are shown as a key=value summary

  @technical
  Scenario: Event count table output formatting
    Given event count results grouped by day
    When rendered as a table
    Then columns are: Date, Count
    And dates use the format "2006-01-02"
    And the total row if present shows "Total" in the date column

  @technical
  Scenario: Event count total-only output formatting
    Given a total event count
    When rendered to stdout
    Then it outputs only the number with no table formatting

  @technical
  Scenario: Events API uses cursor-based pagination
    Given the PostHog Events API returns paginated results with a next URL
    When the client fetches events
    Then it follows the next URL to fetch subsequent pages
    And it combines results from all pages into a single slice
    And it stops when next is null or the limit is reached

  @technical
  Scenario: Timestamps are converted to UTC for API requests
    Given the user provides times in their local timezone
    When the client constructs API requests
    Then all timestamp parameters are sent as UTC ISO 8601 strings

  @technical
  Scenario: Display timestamps are converted to local timezone
    Given the API returns timestamps in UTC
    When the output formatter renders event timestamps
    Then timestamps are converted to the local timezone by default
    And timestamps are kept as UTC when the utc flag is set

  @technical
  Scenario: Event list shows no events found for empty results
    Given no events match the query
    When the event list command renders output
    Then it prints "No events found" to stdout
    And JSON output renders an empty array

  @technical
  Scenario: Event count shows zero for empty results
    Given no events match the query
    When the event count command renders output
    Then total-only output shows 0
    And grouped output shows an empty table with no rows
    And JSON output renders zero counts
