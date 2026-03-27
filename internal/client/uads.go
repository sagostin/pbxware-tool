package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// UAD represents a User Agent Device
type UAD struct {
	Name     string `json:"name"`
	FullName string `json:"fullname"`
	Enabled  bool   `json:"enabled"`
}

// ListUADs returns all available UADs for a tenant
func (c *Client) ListUADs(tenantID int) (map[string]UAD, error) {
	body, err := c.Request("pbxware.uads.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var uads map[string]UAD
	if err := json.Unmarshal(body, &uads); err != nil {
		return nil, fmt.Errorf("failed to parse UADs: %w", err)
	}

	return uads, nil
}

// ActivateUAD activates a UAD on a tenant
func (c *Client) ActivateUAD(tenantID int, uadID string) error {
	_, err := c.Request("pbxware.uads.activate", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     uadID,
	})
	return err
}

// DeactivateUAD deactivates a UAD on a tenant
func (c *Client) DeactivateUAD(tenantID int, uadID string) error {
	_, err := c.Request("pbxware.uads.deactivate", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     uadID,
	})
	return err
}

// CopyEnabledUADs copies all enabled UADs from one tenant to another
func (c *Client) CopyEnabledUADs(fromTenantID, toTenantID int) error {
	sourceUADs, err := c.ListUADs(fromTenantID)
	if err != nil {
		return fmt.Errorf("failed to list source UADs: %w", err)
	}

	activated := 0
	for id, uad := range sourceUADs {
		if uad.Enabled {
			if err := c.ActivateUAD(toTenantID, id); err != nil {
				c.debugLog("Warning: failed to activate UAD %s (%s): %v", id, uad.Name, err)
			} else {
				activated++
				c.debugLog("Activated UAD %s (%s)", id, uad.Name)
			}
		}
	}

	c.debugLog("Activated %d UADs on tenant %d", activated, toTenantID)
	return nil
}
