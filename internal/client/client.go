package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var version = "dev"

type Client struct {
	baseURL    string
	apiKey     string
	projectID  string
	httpClient *http.Client
	maxRetries int
	onRetry    func(attempt int, waitDuration time.Duration)
}

func New(baseURL, apiKey, projectID string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		projectID:  projectID,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		maxRetries: 3,
	}
}

func (c *Client) SetHTTPClient(hc *http.Client) {
	c.httpClient = hc
}

func (c *Client) SetOnRetry(fn func(attempt int, waitDuration time.Duration)) {
	c.onRetry = fn
}

type FeatureFlag struct {
	ID      int              `json:"id"`
	Key     string           `json:"key"`
	Name    string           `json:"name"`
	Active  bool             `json:"active"`
	Filters FeatureFlagFilters `json:"filters"`
	Created string           `json:"created_at"`
}

type FeatureFlagFilters struct {
	Groups []ConditionGroup `json:"groups"`
}

type ConditionGroup struct {
	Properties        []PropertyFilter `json:"properties"`
	RolloutPercentage *float64         `json:"rollout_percentage"`
}

type PropertyFilter struct {
	Key      string      `json:"key"`
	Value    any `json:"value,omitempty"`
	Operator string      `json:"operator"`
	Type     string      `json:"type"`
}

type listResponse struct {
	Count    int           `json:"count"`
	Next     *string       `json:"next"`
	Results  []FeatureFlag `json:"results"`
}

type ListOptions struct {
	Limit  int
	Search string
}

func (c *Client) ListFeatureFlags(opts ListOptions) ([]FeatureFlag, error) {
	var all []FeatureFlag
	offset := 0
	pageSize := 100

	for {
		params := url.Values{}
		params.Set("limit", strconv.Itoa(pageSize))
		params.Set("offset", strconv.Itoa(offset))
		if opts.Search != "" {
			params.Set("search", opts.Search)
		}

		path := fmt.Sprintf("/api/projects/%s/feature_flags/?%s", c.projectID, params.Encode())
		body, err := c.doRequest("GET", path, nil)
		if err != nil {
			return nil, err
		}

		var resp listResponse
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
		offset += pageSize
	}

	return all, nil
}

func (c *Client) GetFeatureFlag(key string) (*FeatureFlag, error) {
	flags, err := c.ListFeatureFlags(ListOptions{Search: key})
	if err != nil {
		return nil, err
	}

	for _, f := range flags {
		if f.Key == key {
			return &f, nil
		}
	}

	return nil, fmt.Errorf("feature flag %q not found", key)
}

type CreateFlagRequest struct {
	Key     string             `json:"key"`
	Name    string             `json:"name,omitempty"`
	Active  bool               `json:"active"`
	Filters FeatureFlagFilters `json:"filters"`
}

func (c *Client) CreateFeatureFlag(req CreateFlagRequest) (*FeatureFlag, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	path := fmt.Sprintf("/api/projects/%s/feature_flags/", c.projectID)
	body, err := c.doRequest("POST", path, data)
	if err != nil {
		return nil, err
	}

	var flag FeatureFlag
	if err := json.Unmarshal(body, &flag); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &flag, nil
}

func (c *Client) UpdateFeatureFlag(id int, updates map[string]any) (*FeatureFlag, error) {
	data, err := json.Marshal(updates)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	path := fmt.Sprintf("/api/projects/%s/feature_flags/%d/", c.projectID, id)
	body, err := c.doRequest("PATCH", path, data)
	if err != nil {
		return nil, err
	}

	var flag FeatureFlag
	if err := json.Unmarshal(body, &flag); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &flag, nil
}

func (c *Client) DeleteFeatureFlag(id int) error {
	path := fmt.Sprintf("/api/projects/%s/feature_flags/%d/", c.projectID, id)
	_, err := c.doRequest("DELETE", path, nil)
	return err
}

type projectListResponse struct {
	Results []Project `json:"results"`
}

type Project struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c *Client) ListProjects() ([]Project, error) {
	body, err := c.doRequest("GET", "/api/projects/", nil)
	if err != nil {
		return nil, err
	}

	var resp projectListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return resp.Results, nil
}

func (c *Client) doRequest(method, path string, payload []byte) ([]byte, error) {
	return c.doRequestWithRetry(method, path, payload, 0)
}

func (c *Client) doRequestWithRetry(method, path string, payload []byte, attempt int) ([]byte, error) {
	reqURL := c.baseURL + path

	var bodyReader io.Reader
	if payload != nil {
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "posthog-cli/"+version)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		if attempt >= c.maxRetries {
			return nil, fmt.Errorf("rate limited after %d retries", c.maxRetries)
		}
		wait := parseRetryAfter(resp.Header.Get("Retry-After"))
		if c.onRetry != nil {
			c.onRetry(attempt+1, wait)
		}
		time.Sleep(wait)
		return c.doRequestWithRetry(method, path, payload, attempt+1)
	}

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func parseRetryAfter(val string) time.Duration {
	if val == "" {
		return time.Second
	}
	seconds, err := strconv.Atoi(val)
	if err != nil {
		return time.Second
	}
	return time.Duration(seconds) * time.Second
}
