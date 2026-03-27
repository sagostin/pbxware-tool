package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Trunk represents a SIP trunk
type Trunk struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Username string `json:"username"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Protocol string `json:"protocol"`
}

// TrunkProvider represents a SIP trunk provider
type TrunkProvider struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListTrunks returns all trunks (optionally filtered by server/tenant)
func (c *Client) ListTrunks(serverID int) (map[string]Trunk, error) {
	params := map[string]string{}
	if serverID > 0 {
		params["server"] = strconv.Itoa(serverID)
	}

	body, err := c.Request("pbxware.trunk.list", params)
	if err != nil {
		return nil, err
	}

	var trunks map[string]Trunk
	if err := json.Unmarshal(body, &trunks); err != nil {
		return nil, fmt.Errorf("failed to parse trunks: %w", err)
	}

	return trunks, nil
}

// GetTrunkConfig returns full configuration for a trunk
func (c *Client) GetTrunkConfig(serverID int, trunkID string) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.trunk.configuration", map[string]string{
		"server":  strconv.Itoa(serverID),
		"trunkid": trunkID,
	})
	if err != nil {
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, fmt.Errorf("failed to parse trunk config: %w", err)
	}

	return config, nil
}

// CreateTrunk creates a new trunk
func (c *Client) CreateTrunk(serverID int, params map[string]string) (int, error) {
	params["server"] = strconv.Itoa(serverID)

	body, err := c.Request("pbxware.trunk.add", params)
	if err != nil {
		return 0, err
	}

	var result struct {
		Success string `json:"success"`
		ID      int    `json:"id"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.ID, nil
}

// UpdateTrunk updates a trunk
func (c *Client) UpdateTrunk(serverID int, trunkID string, params map[string]string) error {
	params["server"] = strconv.Itoa(serverID)
	params["id"] = trunkID

	_, err := c.Request("pbxware.trunk.edit", params)
	return err
}

// DeleteTrunk deletes a trunk
func (c *Client) DeleteTrunk(trunkID string) error {
	_, err := c.Request("pbxware.trunk.delete", map[string]string{
		"id": trunkID,
	})
	return err
}

// ListProviders returns available SIP trunk providers
func (c *Client) ListProviders(serverID int) (map[string]TrunkProvider, error) {
	params := map[string]string{}
	if serverID > 0 {
		params["server"] = strconv.Itoa(serverID)
	}

	body, err := c.Request("pbxware.trunk.providers", params)
	if err != nil {
		return nil, err
	}

	var providers map[string]TrunkProvider
	if err := json.Unmarshal(body, &providers); err != nil {
		return nil, fmt.Errorf("failed to parse providers: %w", err)
	}

	return providers, nil
}
