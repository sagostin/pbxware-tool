package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// IVR represents an IVR/Auto Attendant
type IVR struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Ext         string `json:"ext"`
	Description string `json:"description"`
}

// RingGroup represents a Ring Group
type RingGroup struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Ext          string `json:"ext"`
	Destinations string `json:"destinations"`
	LastDest     string `json:"last_dest"`
	LastDestVM   string `json:"last_dest_vm"`
}

// EnhancedRingGroup represents an Enhanced Ring Group
type EnhancedRingGroup struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Ext     string `json:"ext"`
	Members string `json:"members"`
}

// ListIVRs returns all IVRs for a tenant
func (c *Client) ListIVRs(tenantID int) (map[string]IVR, error) {
	body, err := c.Request("pbxware.ivr.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var ivrs map[string]IVR
	if err := json.Unmarshal(body, &ivrs); err != nil {
		return nil, fmt.Errorf("failed to parse IVRs: %w", err)
	}

	return ivrs, nil
}

// GetIVRConfig returns full configuration for an IVR
func (c *Client) GetIVRConfig(tenantID, ivrID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.ivr.configuration", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(ivrID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse IVR config: %w", err)
	}

	for _, cfg := range result {
		return cfg, nil
	}

	return nil, fmt.Errorf("IVR %d not found", ivrID)
}

// CreateIVR creates a new IVR
func (c *Client) CreateIVR(tenantID int, name, ext string, params map[string]string) (int, error) {
	params["server"] = strconv.Itoa(tenantID)
	params["name"] = name
	params["ext"] = ext

	body, err := c.Request("pbxware.ivr.add", params)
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

// DuplicateIVR duplicates an IVR with a new extension and name
func (c *Client) DuplicateIVR(tenantID, sourceIVRID int, newExt, newName string) (int, error) {
	// Get source IVR config
	config, err := c.GetIVRConfig(tenantID, sourceIVRID)
	if err != nil {
		return 0, fmt.Errorf("failed to get source IVR: %w", err)
	}

	// Build params from config
	params := make(map[string]string)
	for k, v := range config {
		if k != "id" && k != "ext" && k != "name" {
			params[k] = fmt.Sprintf("%v", v)
		}
	}

	return c.CreateIVR(tenantID, newName, newExt, params)
}

// CloneIVRCrossTenant copies a single IVR from one tenant to another
func (c *Client) CloneIVRCrossTenant(fromTenantID, toTenantID, sourceIVRID int) (int, error) {
	config, err := c.GetIVRConfig(fromTenantID, sourceIVRID)
	if err != nil {
		return 0, fmt.Errorf("failed to get source IVR config: %w", err)
	}

	// Extract name and ext from config
	name := fmt.Sprintf("%v", config["name"])
	ext := fmt.Sprintf("%v", config["ext"])

	// Build params, copying everything except id
	params := make(map[string]string)
	for k, v := range config {
		if k != "id" {
			params[k] = fmt.Sprintf("%v", v)
		}
	}

	c.debugLog("Cloning IVR '%s' (ext %s) from tenant %d to %d", name, ext, fromTenantID, toTenantID)
	return c.CreateIVR(toTenantID, name, ext, params)
}

// CopyAllIVRs copies all IVRs from one tenant to another
func (c *Client) CopyAllIVRs(fromTenantID, toTenantID int) (int, error) {
	ivrs, err := c.ListIVRs(fromTenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list source IVRs: %w", err)
	}

	copied := 0
	for idStr, ivr := range ivrs {
		id, _ := strconv.Atoi(idStr)
		newID, err := c.CloneIVRCrossTenant(fromTenantID, toTenantID, id)
		if err != nil {
			c.debugLog("Warning: failed to clone IVR '%s' (ext %s): %v", ivr.Name, ivr.Ext, err)
			continue
		}
		c.debugLog("Cloned IVR '%s' ext %s -> new ID %d", ivr.Name, ivr.Ext, newID)
		copied++
	}

	c.debugLog("Copied %d/%d IVRs from tenant %d to %d", copied, len(ivrs), fromTenantID, toTenantID)
	return copied, nil
}

// ListRingGroups returns all Ring Groups for a tenant
func (c *Client) ListRingGroups(tenantID int) (map[string]RingGroup, error) {
	body, err := c.Request("pbxware.ring_group.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var rgs map[string]RingGroup
	if err := json.Unmarshal(body, &rgs); err != nil {
		return nil, fmt.Errorf("failed to parse Ring Groups: %w", err)
	}

	return rgs, nil
}

// ListERGs returns all Enhanced Ring Groups for a tenant
func (c *Client) ListERGs(tenantID int) (map[string]EnhancedRingGroup, error) {
	body, err := c.Request("pbxware.erg.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var ergs map[string]EnhancedRingGroup
	if err := json.Unmarshal(body, &ergs); err != nil {
		return nil, fmt.Errorf("failed to parse ERGs: %w", err)
	}

	return ergs, nil
}

// CreateERG creates a new Enhanced Ring Group
func (c *Client) CreateERG(tenantID int, name, ext string, params map[string]string) (int, error) {
	params["server"] = strconv.Itoa(tenantID)
	params["name"] = name
	params["ext"] = ext

	body, err := c.Request("pbxware.erg.add", params)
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
