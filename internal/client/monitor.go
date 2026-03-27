package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// MonitorExtension represents a monitored extension
type MonitorExtension struct {
	Ext    string `json:"ext"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// ListMonitorExtensions returns monitored extensions
func (c *Client) ListMonitorExtensions(tenantID int) (map[string]MonitorExtension, error) {
	params := map[string]string{}
	if tenantID > 0 {
		params["server"] = strconv.Itoa(tenantID)
	}

	body, err := c.Request("pbxware.monitor.list", params)
	if err != nil {
		return nil, err
	}

	var exts map[string]MonitorExtension
	if err := json.Unmarshal(body, &exts); err != nil {
		return nil, fmt.Errorf("failed to parse monitor extensions: %w", err)
	}

	return exts, nil
}

// GetLiveCalls returns live/active calls
func (c *Client) GetLiveCalls() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.monitor.live_calls", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse live calls: %w", err)
	}

	return result, nil
}

// GetLiveTrunks returns live trunk status
func (c *Client) GetLiveTrunks() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.monitor.trunks", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse live trunks: %w", err)
	}

	return result, nil
}
