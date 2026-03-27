package client

import (
	"encoding/json"
	"fmt"
)

// DashboardExtOnline represents online extension status
type DashboardExtOnline struct {
	Total  int `json:"total"`
	Online int `json:"online"`
}

// GetExtOnline returns online extension count
func (c *Client) GetExtOnline() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.ext_online", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ext online: %w", err)
	}

	return result, nil
}

// GetServices returns PBXware service status
func (c *Client) GetServices() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.services", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse services: %w", err)
	}

	return result, nil
}

// GetSIPRegistrations returns SIP registration status
func (c *Client) GetSIPRegistrations() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.sip_registrations", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse SIP registrations: %w", err)
	}

	return result, nil
}

// GetCallsOverview returns active call stats
func (c *Client) GetCallsOverview() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.calls", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse calls overview: %w", err)
	}

	return result, nil
}

// GetDiskUsage returns disk usage
func (c *Client) GetDiskUsage() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.disk_usage", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse disk usage: %w", err)
	}

	return result, nil
}

// GetCPU returns CPU usage
func (c *Client) GetCPU() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.cpu", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse CPU: %w", err)
	}

	return result, nil
}

// GetMemory returns memory usage
func (c *Client) GetMemory() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.dashboard.memory", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse memory: %w", err)
	}

	return result, nil
}
