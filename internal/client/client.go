package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is the PBXware API client
type Client struct {
	Host       string
	APIKey     string
	HTTPClient *http.Client
	Verbose    bool
	LogWriter  io.Writer
}

// NewClient creates a new PBXware API client
func NewClient(host, apiKey string) *Client {
	return &Client{
		Host:   host,
		APIKey: apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Verbose:   false,
		LogWriter: io.Discard,
	}
}

// NewClientWithVerbose creates a client with verbose logging enabled
func NewClientWithVerbose(host, apiKey string, verbose bool) *Client {
	c := NewClient(host, apiKey)
	c.Verbose = verbose
	return c
}

// APIResponse represents a generic API response
type APIResponse struct {
	Success string          `json:"success,omitempty"`
	Error   string          `json:"error,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
}

// debugLog prints debug information when verbose mode is enabled
func (c *Client) debugLog(format string, args ...interface{}) {
	if c.Verbose && c.LogWriter != nil {
		fmt.Fprintf(c.LogWriter, "[DEBUG] "+format+"\n", args...)
	}
}

// Request makes an API request to PBXware
func (c *Client) Request(action string, params map[string]string) ([]byte, error) {
	// Build URL - support both http:// and https:// prefixes in host
	scheme := "https"
	host := c.Host

	// If host already includes scheme, use it
	if strings.HasPrefix(host, "http://") {
		scheme = "http"
		host = strings.TrimPrefix(host, "http://")
	} else if strings.HasPrefix(host, "https://") {
		scheme = "https"
		host = strings.TrimPrefix(host, "https://")
	}

	u, err := url.Parse(fmt.Sprintf("%s://%s/index.php", scheme, host))
	if err != nil {
		return nil, fmt.Errorf("invalid host: %w", err)
	}

	q := u.Query()
	q.Set("apikey", c.APIKey)
	q.Set("action", action)
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// Build debug URL (mask API key for security)
	debugURL := strings.Replace(u.String(), c.APIKey, "***APIKEY***", 1)
	c.debugLog("Request: GET %s", debugURL)
	c.debugLog("Action: %s", action)
	if len(params) > 0 {
		c.debugLog("Params: %v", params)
	}

	startTime := time.Now()
	resp, err := c.HTTPClient.Get(u.String())
	elapsed := time.Since(startTime)

	if err != nil {
		c.debugLog("Request failed after %v: %v", elapsed, err)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	c.debugLog("Response status: %d (%v)", resp.StatusCode, elapsed)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.debugLog("Failed to read response body: %v", err)
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Log response body (truncate if too long)
	bodyStr := string(body)
	if len(bodyStr) > 500 {
		c.debugLog("Response body (truncated): %s...", bodyStr[:500])
	} else {
		c.debugLog("Response body: %s", bodyStr)
	}

	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("API error: status %d, body: %s", resp.StatusCode, bodyStr)
		c.debugLog("Error: %s", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	// Check for API-level errors
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err == nil && apiResp.Error != "" {
		c.debugLog("API returned error: %s", apiResp.Error)
		return nil, fmt.Errorf("API error: %s", apiResp.Error)
	}

	c.debugLog("Request successful")
	return body, nil
}

// RequestWithRetry makes an API request with retry logic
func (c *Client) RequestWithRetry(action string, params map[string]string, maxRetries int) ([]byte, error) {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		c.debugLog("Attempt %d/%d for action: %s", i+1, maxRetries, action)
		body, err := c.Request(action, params)
		if err == nil {
			return body, nil
		}
		lastErr = err
		c.debugLog("Attempt %d failed: %v, retrying in %ds...", i+1, err, i+1)
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}
