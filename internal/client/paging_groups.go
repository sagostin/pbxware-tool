package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// PagingGroup represents a paging group
type PagingGroup struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Number       string `json:"number"`
	Quiet        string `json:"quiet"`
	Destinations string `json:"destinations"`
}

// ListPagingGroups returns all paging groups for a tenant
func (c *Client) ListPagingGroups(tenantID int) (map[string]PagingGroup, error) {
	body, err := c.Request("pbxware.paging_group.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var groups map[string]PagingGroup
	if err := json.Unmarshal(body, &groups); err != nil {
		return nil, fmt.Errorf("failed to parse paging groups: %w", err)
	}

	return groups, nil
}

// CreatePagingGroup creates a new paging group
func (c *Client) CreatePagingGroup(tenantID int, name, number string, destinations string, quiet int) (int, error) {
	params := map[string]string{
		"server":       strconv.Itoa(tenantID),
		"name":         name,
		"number":       number,
		"quiet":        strconv.Itoa(quiet),
		"destinations": destinations,
	}

	body, err := c.Request("pbxware.paging_group.add", params)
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

// UpdatePagingGroup updates a paging group
func (c *Client) UpdatePagingGroup(tenantID, pgID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(pgID)

	_, err := c.Request("pbxware.paging_group.edit", params)
	return err
}

// DeletePagingGroup deletes a paging group
func (c *Client) DeletePagingGroup(tenantID, pgID int) error {
	_, err := c.Request("pbxware.paging_group.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(pgID),
	})
	return err
}
