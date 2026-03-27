package client

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// RingGroupFull represents a Ring Group with full config
type RingGroupFull struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Ext          string `json:"ext"`
	Destinations string `json:"destinations"`
	LastDest     string `json:"last_dest"`
	LastDestVM   string `json:"last_dest_vm"`
}

// GetRingGroupConfig returns full configuration for a Ring Group
func (c *Client) GetRingGroupConfig(tenantID, rgID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.ring_group.configuration", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(rgID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ring group config: %w", err)
	}

	return result, nil
}

// CreateRingGroup creates a new Ring Group
func (c *Client) CreateRingGroup(tenantID int, name, ext string, params map[string]string) (int, error) {
	params["server"] = strconv.Itoa(tenantID)
	params["name"] = name
	params["ext"] = ext

	body, err := c.Request("pbxware.ring_group.add", params)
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

// UpdateRingGroup updates a Ring Group
func (c *Client) UpdateRingGroup(tenantID, rgID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(rgID)

	_, err := c.Request("pbxware.ring_group.edit", params)
	return err
}

// DeleteRingGroup deletes a Ring Group
func (c *Client) DeleteRingGroup(tenantID, rgID int) error {
	_, err := c.Request("pbxware.ring_group.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(rgID),
	})
	return err
}

// DuplicateRingGroup duplicates a Ring Group with a new extension and name
func (c *Client) DuplicateRingGroup(tenantID, sourceRGID int, newExt, newName string) (int, error) {
	config, err := c.GetRingGroupConfig(tenantID, sourceRGID)
	if err != nil {
		return 0, fmt.Errorf("failed to get source ring group: %w", err)
	}

	params := make(map[string]string)
	for k, v := range config {
		if k != "id" && k != "ext" && k != "name" {
			params[k] = fmt.Sprintf("%v", v)
		}
	}

	return c.CreateRingGroup(tenantID, newName, newExt, params)
}

// CloneRingGroupCrossTenant copies a Ring Group from one tenant to another
func (c *Client) CloneRingGroupCrossTenant(fromTenantID, toTenantID, sourceRGID int) (int, error) {
	config, err := c.GetRingGroupConfig(fromTenantID, sourceRGID)
	if err != nil {
		return 0, fmt.Errorf("failed to get source ring group config: %w", err)
	}

	name := fmt.Sprintf("%v", config["name"])
	ext := fmt.Sprintf("%v", config["ext"])

	params := make(map[string]string)
	for k, v := range config {
		if k != "id" {
			params[k] = fmt.Sprintf("%v", v)
		}
	}

	c.debugLog("Cloning Ring Group '%s' (ext %s) from tenant %d to %d", name, ext, fromTenantID, toTenantID)
	return c.CreateRingGroup(toTenantID, name, ext, params)
}

// CopyAllRingGroups copies all Ring Groups from one tenant to another
func (c *Client) CopyAllRingGroups(fromTenantID, toTenantID int) (int, error) {
	rgs, err := c.ListRingGroups(fromTenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list source ring groups: %w", err)
	}

	copied := 0
	for idStr, rg := range rgs {
		id, _ := strconv.Atoi(idStr)
		newID, err := c.CloneRingGroupCrossTenant(fromTenantID, toTenantID, id)
		if err != nil {
			c.debugLog("Warning: failed to clone Ring Group '%s' (ext %s): %v", rg.Name, rg.Ext, err)
			continue
		}
		c.debugLog("Cloned Ring Group '%s' ext %s -> new ID %d", rg.Name, rg.Ext, newID)
		copied++
	}

	c.debugLog("Copied %d/%d Ring Groups from tenant %d to %d", copied, len(rgs), fromTenantID, toTenantID)
	return copied, nil
}

// GetERGConfig returns full configuration for an Enhanced Ring Group
func (c *Client) GetERGConfig(tenantID, ergID int) (map[string]interface{}, error) {
	// ERG config is typically retrieved via list + specific fields
	ergs, err := c.ListERGs(tenantID)
	if err != nil {
		return nil, err
	}

	ergIDStr := strconv.Itoa(ergID)
	for id, erg := range ergs {
		if id == ergIDStr {
			return map[string]interface{}{
				"name": erg.Name,
				"ext":  erg.Ext,
			}, nil
		}
	}

	return nil, fmt.Errorf("ERG %d not found", ergID)
}

// GetERGMembers returns members for an ERG (from the ERG list data)
func (c *Client) GetERGMembers(tenantID, ergID int) (string, error) {
	ergs, err := c.ListERGs(tenantID)
	if err != nil {
		return "", err
	}

	ergIDStr := strconv.Itoa(ergID)
	for id, erg := range ergs {
		if id == ergIDStr {
			return erg.Members, nil
		}
	}

	return "", fmt.Errorf("ERG %d not found", ergID)
}

// DuplicateERG duplicates an ERG with its members and settings.
// Since ERG add only accepts 5 params, we create then immediately
// edit with all 43 edit-only configuration fields.
func (c *Client) DuplicateERG(tenantID, sourceERGID int, newExt, newName string) (int, error) {
	// Get source ERG info from list
	ergs, err := c.ListERGs(tenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list ERGs: %w", err)
	}

	sourceIDStr := strconv.Itoa(sourceERGID)
	var sourceERG *EnhancedRingGroup
	for id, erg := range ergs {
		if id == sourceIDStr {
			ergCopy := erg
			sourceERG = &ergCopy
			break
		}
	}
	if sourceERG == nil {
		return 0, fmt.Errorf("source ERG %d not found", sourceERGID)
	}

	// Step 1: Create the ERG (only 5 params accepted by add)
	newID, err := c.CreateERG(tenantID, newName, newExt, map[string]string{})
	if err != nil {
		return 0, fmt.Errorf("failed to create ERG: %w", err)
	}

	// Step 2: Apply edit-only settings via pbxware.erg.edit
	// These are the 43 fields only configurable after creation
	editParams := map[string]string{
		"name":                        newName,
		"ext":                         newExt,
		"ring_strategy":               "linear",
		"member_ring_timeout":         "20",
		"autofill":                    "yes",
		"ring_inuse":                  "no",
		"retry_timeout":               "30",
		"timeout_restart":             "no",
		"wrapup_time":                 "15",
		"max_wait_callers":            "10",
		"max_wait_seconds":            "300",
		"rings_answer":                "0",
		"record":                      "no",
		"incoming_options":            "r",
		"ring_timeout":                "30",
		"leave_when_empty":            "no",
		"prioritize_timeout":          "no",
		"announce_holdtime":           "no",
		"announce_position":           "no",
		"announce_frequency":          "60",
		"min_announce_frequency":      "2",
		"announce_r_seconds":          "10",
		"periodic_announce_frequency": "30",
		"first_periodic_announce":     "15",
		"static_login":                "no",
		"member_es_disable":           "no",
		"wake_mobile":                 "no",
		"use_exit_digit":              "no",
		"redirect_vm":                 "no",
		"max_wait_dest_vm":            "no",
		"empty_dest_vm":               "no",
		"exit_vm":                     "no",
		"enable_notification":         "no",
	}

	if err := c.UpdateERG(tenantID, newID, editParams); err != nil {
		c.debugLog("Warning: ERG created but failed to apply edit-only settings: %v", err)
	}

	// Step 3: Copy members if present
	if sourceERG.Members != "" {
		members := strings.Split(sourceERG.Members, ",")
		penalties := make([]string, len(members))
		for i := range penalties {
			penalties[i] = "0"
		}

		_, err := c.Request("pbxware.erg.members", map[string]string{
			"server":    strconv.Itoa(tenantID),
			"id":        strconv.Itoa(newID),
			"numbers":   strings.Join(members, ","),
			"penalties": strings.Join(penalties, ","),
		})
		if err != nil {
			c.debugLog("Warning: ERG created but failed to copy members: %v", err)
		} else {
			c.debugLog("Copied %d members to new ERG %d", len(members), newID)
		}
	}

	return newID, nil
}

// CloneERGCrossTenant copies a single ERG from one tenant to another
func (c *Client) CloneERGCrossTenant(fromTenantID, toTenantID, sourceERGID int) (int, error) {
	// Get source ERG info from list
	ergs, err := c.ListERGs(fromTenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list source ERGs: %w", err)
	}

	sourceIDStr := strconv.Itoa(sourceERGID)
	var sourceERG *EnhancedRingGroup
	for id, erg := range ergs {
		if id == sourceIDStr {
			ergCopy := erg
			sourceERG = &ergCopy
			break
		}
	}
	if sourceERG == nil {
		return 0, fmt.Errorf("source ERG %d not found on tenant %d", sourceERGID, fromTenantID)
	}

	c.debugLog("Cloning ERG '%s' (ext %s) from tenant %d to %d", sourceERG.Name, sourceERG.Ext, fromTenantID, toTenantID)

	// Create + edit (same approach as DuplicateERG)
	newID, err := c.CreateERG(toTenantID, sourceERG.Name, sourceERG.Ext, map[string]string{})
	if err != nil {
		return 0, fmt.Errorf("failed to create ERG: %w", err)
	}

	// Apply edit-only settings with reasonable defaults
	editParams := map[string]string{
		"name":                        sourceERG.Name,
		"ext":                         sourceERG.Ext,
		"ring_strategy":               "linear",
		"member_ring_timeout":         "20",
		"autofill":                    "yes",
		"ring_inuse":                  "no",
		"retry_timeout":               "30",
		"timeout_restart":             "no",
		"wrapup_time":                 "15",
		"max_wait_callers":            "10",
		"max_wait_seconds":            "300",
		"rings_answer":                "0",
		"record":                      "no",
		"incoming_options":            "r",
		"ring_timeout":                "30",
		"leave_when_empty":            "no",
		"prioritize_timeout":          "no",
		"announce_holdtime":           "no",
		"announce_position":           "no",
		"announce_frequency":          "60",
		"min_announce_frequency":      "2",
		"announce_r_seconds":          "10",
		"periodic_announce_frequency": "30",
		"first_periodic_announce":     "15",
		"static_login":                "no",
		"member_es_disable":           "no",
		"wake_mobile":                 "no",
		"use_exit_digit":              "no",
		"redirect_vm":                 "no",
		"max_wait_dest_vm":            "no",
		"empty_dest_vm":               "no",
		"exit_vm":                     "no",
		"enable_notification":         "no",
	}

	if err := c.UpdateERG(toTenantID, newID, editParams); err != nil {
		c.debugLog("Warning: ERG created but failed to apply settings: %v", err)
	}

	// Copy members if present
	if sourceERG.Members != "" {
		members := strings.Split(sourceERG.Members, ",")
		penalties := make([]string, len(members))
		for i := range penalties {
			penalties[i] = "0"
		}

		_, err := c.Request("pbxware.erg.members", map[string]string{
			"server":    strconv.Itoa(toTenantID),
			"id":        strconv.Itoa(newID),
			"numbers":   strings.Join(members, ","),
			"penalties": strings.Join(penalties, ","),
		})
		if err != nil {
			c.debugLog("Warning: ERG created but failed to copy members: %v", err)
		} else {
			c.debugLog("Copied %d members to new ERG %d", len(members), newID)
		}
	}

	return newID, nil
}

// CopyAllERGs copies all Enhanced Ring Groups from one tenant to another
func (c *Client) CopyAllERGs(fromTenantID, toTenantID int) (int, error) {
	ergs, err := c.ListERGs(fromTenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list source ERGs: %w", err)
	}

	copied := 0
	for idStr, erg := range ergs {
		id, _ := strconv.Atoi(idStr)
		newID, err := c.CloneERGCrossTenant(fromTenantID, toTenantID, id)
		if err != nil {
			c.debugLog("Warning: failed to clone ERG '%s' (ext %s): %v", erg.Name, erg.Ext, err)
			continue
		}
		c.debugLog("Cloned ERG '%s' ext %s -> new ID %d", erg.Name, erg.Ext, newID)
		copied++
	}

	c.debugLog("Copied %d/%d ERGs from tenant %d to %d", copied, len(ergs), fromTenantID, toTenantID)
	return copied, nil
}

// UpdateERG updates an Enhanced Ring Group
func (c *Client) UpdateERG(tenantID, ergID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(ergID)

	_, err := c.Request("pbxware.erg.edit", params)
	return err
}

// DeleteERG deletes an Enhanced Ring Group
func (c *Client) DeleteERG(tenantID, ergID int) error {
	_, err := c.Request("pbxware.erg.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(ergID),
	})
	return err
}

// UpdateIVR updates an IVR
func (c *Client) UpdateIVR(tenantID, ivrID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(ivrID)

	_, err := c.Request("pbxware.ivr.edit", params)
	return err
}

// DeleteIVR deletes an IVR
func (c *Client) DeleteIVR(tenantID, ivrID int) error {
	_, err := c.Request("pbxware.ivr.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(ivrID),
	})
	return err
}
