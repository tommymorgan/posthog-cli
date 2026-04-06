package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

type Event struct {
	ID         string         `json:"id"`
	Event      string         `json:"event"`
	Timestamp  string         `json:"timestamp"`
	PersonID   string         `json:"distinct_id"`
	Properties map[string]any `json:"properties"`
}

type EventListResponse struct {
	Next    *string `json:"next"`
	Results []Event `json:"results"`
}

type ListEventsOptions struct {
	Event    string
	After    string
	Before   string
	PersonID string
	Limit    int
}

func (c *Client) ListEvents(opts ListEventsOptions) ([]Event, error) {
	var all []Event

	params := url.Values{}
	if opts.Event != "" {
		params.Set("event", opts.Event)
	}
	if opts.After != "" {
		params.Set("after", opts.After)
	}
	if opts.Before != "" {
		params.Set("before", opts.Before)
	}
	if opts.PersonID != "" {
		params.Set("person_id", opts.PersonID)
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	params.Set("limit", strconv.Itoa(limit))

	path := fmt.Sprintf("/api/projects/%s/events/?%s", c.projectID, params.Encode())

	for {
		body, err := c.doRequest("GET", path, nil)
		if err != nil {
			return nil, err
		}

		var resp EventListResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("parsing response: %w", err)
		}

		all = append(all, resp.Results...)

		if opts.Limit > 0 && len(all) >= opts.Limit {
			return all[:opts.Limit], nil
		}

		if resp.Next == nil || len(resp.Results) == 0 {
			break
		}

		nextURL, err := url.Parse(*resp.Next)
		if err != nil {
			return nil, fmt.Errorf("parsing pagination URL %q: %w", *resp.Next, err)
		}
		path = nextURL.RequestURI()
	}

	return all, nil
}

type CountEventsOptions struct {
	Query string
}

type QueryResponse struct {
	Results [][]any `json:"results"`
}

type hogQLQueryRequest struct {
	Query hogQLQueryBody `json:"query"`
}

type hogQLQueryBody struct {
	Kind  string `json:"kind"`
	Query string `json:"query"`
}

func (c *Client) CountEvents(opts CountEventsOptions) (*QueryResponse, error) {
	reqBody := hogQLQueryRequest{
		Query: hogQLQueryBody{
			Kind:  "HogQLQuery",
			Query: opts.Query,
		},
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	path := fmt.Sprintf("/api/projects/%s/query/", c.projectID)
	body, err := c.doRequest("POST", path, data)
	if err != nil {
		return nil, err
	}

	var resp QueryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &resp, nil
}
