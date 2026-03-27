package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// SMSTrunk represents an SMS trunk
type SMSTrunk struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	Enabled     string `json:"enabled"`
	Description string `json:"description"`
}

// SMSTrunkTenantAssignment represents SMS trunk to tenant mapping
type SMSTrunkTenantAssignment struct {
	TenantID   int    `json:"tenant_id"`
	TenantName string `json:"tenant_name"`
	TrunkID    int    `json:"trunk_id"`
	TrunkName  string `json:"trunk_name"`
}

// ListSMSTrunks returns all SMS trunks
func (c *Client) ListSMSTrunks() (map[string]SMSTrunk, error) {
	body, err := c.Request("pbxware.sms.trunks.list", nil)
	if err != nil {
		return nil, err
	}

	var trunks map[string]SMSTrunk
	if err := json.Unmarshal(body, &trunks); err != nil {
		return nil, fmt.Errorf("failed to parse SMS trunks: %w", err)
	}

	return trunks, nil
}

// GetSMSTrunkConfig returns configuration for an SMS trunk
func (c *Client) GetSMSTrunkConfig(trunkID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.sms.trunks.configuration", map[string]string{
		"id": strconv.Itoa(trunkID),
	})
	if err != nil {
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, fmt.Errorf("failed to parse SMS trunk config: %w", err)
	}

	return config, nil
}

// CreateSMSTrunk creates a new SMS trunk
func (c *Client) CreateSMSTrunk(params map[string]string) (int, error) {
	body, err := c.Request("pbxware.sms.trunks.add", params)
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

// UpdateSMSTrunk updates an SMS trunk
func (c *Client) UpdateSMSTrunk(trunkID int, params map[string]string) error {
	params["id"] = strconv.Itoa(trunkID)

	_, err := c.Request("pbxware.sms.trunks.edit", params)
	return err
}

// DeleteSMSTrunk deletes an SMS trunk
func (c *Client) DeleteSMSTrunk(trunkID int) error {
	_, err := c.Request("pbxware.sms.trunks.delete", map[string]string{
		"id": strconv.Itoa(trunkID),
	})
	return err
}

// ListSMSTrunkTenants returns the SMS trunk to tenant assignment list
func (c *Client) ListSMSTrunkTenants() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.sms.trunks.tenants.list", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse SMS trunk tenants: %w", err)
	}

	return result, nil
}

// GetTenantSMSTrunk returns the SMS trunk assigned to a tenant
func (c *Client) GetTenantSMSTrunk(tenantID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.sms.trunks.tenants.get", map[string]string{
		"tenant": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse tenant SMS trunk: %w", err)
	}

	return result, nil
}

// SetTenantSMSTrunk assigns an SMS trunk to a tenant
func (c *Client) SetTenantSMSTrunk(tenantID, trunkID int) error {
	_, err := c.Request("pbxware.sms.trunks.tenants.set", map[string]string{
		"tenant": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(trunkID),
	})
	return err
}

// CopyTenantSMSTrunk copies the SMS trunk assignment from one tenant to another
func (c *Client) CopyTenantSMSTrunk(fromTenantID, toTenantID int) error {
	// Get source tenant's SMS trunk assignment
	info, err := c.GetTenantSMSTrunk(fromTenantID)
	if err != nil {
		c.debugLog("No SMS trunk found on template tenant %d: %v", fromTenantID, err)
		return nil // Not an error — template may not have SMS
	}

	// Extract trunk ID from the response
	var trunkID int
	if v, ok := info["id"]; ok {
		switch val := v.(type) {
		case float64:
			trunkID = int(val)
		case string:
			trunkID, _ = strconv.Atoi(val)
		}
	}
	// Also try "trunk_id" key
	if trunkID == 0 {
		if v, ok := info["trunk_id"]; ok {
			switch val := v.(type) {
			case float64:
				trunkID = int(val)
			case string:
				trunkID, _ = strconv.Atoi(val)
			}
		}
	}

	if trunkID == 0 {
		c.debugLog("Template tenant %d has no SMS trunk assigned", fromTenantID)
		return nil
	}

	c.debugLog("Copying SMS trunk %d from tenant %d to tenant %d", trunkID, fromTenantID, toTenantID)
	return c.SetTenantSMSTrunk(toTenantID, trunkID)
}
