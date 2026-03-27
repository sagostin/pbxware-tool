package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// DIDGroup represents a DID group
type DIDGroup struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListDIDGroups returns all DID groups
func (c *Client) ListDIDGroups() (map[string]DIDGroup, error) {
	body, err := c.Request("pbxware.didgroup.list", nil)
	if err != nil {
		return nil, err
	}

	var groups map[string]DIDGroup
	if err := json.Unmarshal(body, &groups); err != nil {
		return nil, fmt.Errorf("failed to parse DID groups: %w", err)
	}

	return groups, nil
}

// CreateDIDGroup creates a new DID group
func (c *Client) CreateDIDGroup(name string) (int, error) {
	body, err := c.Request("pbxware.didgroup.add", map[string]string{
		"name": name,
	})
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

// UpdateDIDGroup updates a DID group
func (c *Client) UpdateDIDGroup(groupID int, name string) error {
	_, err := c.Request("pbxware.didgroup.edit", map[string]string{
		"id":   strconv.Itoa(groupID),
		"name": name,
	})
	return err
}

// DeleteDIDGroup deletes a DID group
func (c *Client) DeleteDIDGroup(groupID int) error {
	_, err := c.Request("pbxware.didgroup.delete", map[string]string{
		"id": strconv.Itoa(groupID),
	})
	return err
}
