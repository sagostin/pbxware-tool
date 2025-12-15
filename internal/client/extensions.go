package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Extension represents an extension
type Extension struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Ext      string `json:"ext"`
	Protocol string `json:"protocol"`
	Location string `json:"location"`
	Status   string `json:"status"`
	UAName   string `json:"ua_name"`
}

// ExtensionConfig represents full extension configuration
type ExtensionConfig struct {
	Extension
	Pin          string                 `json:"pin"`
	UserLanguage string                 `json:"user_language"`
	Options      map[string]interface{} `json:"options"`
}

// ListExtensions returns all extensions for a tenant
func (c *Client) ListExtensions(tenantID int) (map[string]Extension, error) {
	body, err := c.Request("pbxware.ext.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var extensions map[string]Extension
	if err := json.Unmarshal(body, &extensions); err != nil {
		return nil, fmt.Errorf("failed to parse extensions: %w", err)
	}

	return extensions, nil
}

// GetExtensionConfig returns full configuration for an extension
func (c *Client) GetExtensionConfig(tenantID, extID int) (*ExtensionConfig, error) {
	body, err := c.Request("pbxware.ext.configuration", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(extID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]ExtensionConfig
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse extension config: %w", err)
	}

	for _, cfg := range result {
		cfg.ID = extID
		return &cfg, nil
	}

	return nil, fmt.Errorf("extension %d not found", extID)
}

// CreateExtension creates a new extension with all required fields
func (c *Client) CreateExtension(tenantID int, ext, name, email string) (int, error) {
	// Generate a password that meets PBXware requirements:
	// At least 8 chars, uppercase, lowercase, number, special char (%*!_-)
	secret := fmt.Sprintf("Ext%s_%d!", ext, tenantID)

	params := map[string]string{
		"server":        strconv.Itoa(tenantID),
		"ext":           ext,
		"name":          name,
		"email":         email,
		"prot":          "sip",                        // Required: protocol
		"status":        "1",                          // Required: active
		"location":      "2",                          // Required: location ID
		"ua":            "50",                         // User agent
		"secret":        secret,                       // SIP password
		"pin":           fmt.Sprintf("%04s", ext)[:4], // Voicemail PIN (4 digits)
		"incominglimit": "2",                          // Incoming call limit
		"outgoinglimit": "2",                          // Outgoing call limit
		"voicemail":     "1",                          // Enable voicemail
	}

	body, err := c.Request("pbxware.ext.add", params)
	if err != nil {
		return 0, err
	}

	// API may return ID as string or int
	var result struct {
		Success string `json:"success"`
		ID      string `json:"id"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		c.debugLog("Extension add response: %s", string(body))
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	id, _ := strconv.Atoi(result.ID)
	return id, nil
}

// UpdateExtension updates extension settings
func (c *Client) UpdateExtension(tenantID, extID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(extID)

	_, err := c.Request("pbxware.ext.edit", params)
	return err
}

// CopyExtensionSettings copies settings from source to target extensions
func (c *Client) CopyExtensionSettings(tenantID, sourceExtID int, targetExtIDs []int, settings []string) error {
	// Get source extension config
	sourceConfig, err := c.GetExtensionConfig(tenantID, sourceExtID)
	if err != nil {
		return fmt.Errorf("failed to get source extension: %w", err)
	}

	// Build params from source based on selected settings
	params := make(map[string]string)

	for _, setting := range settings {
		switch setting {
		case "voicemail":
			if v, ok := sourceConfig.Options["voicemail"]; ok {
				params["voicemail"] = fmt.Sprintf("%v", v)
			}
		case "forwarding":
			// Copy call forwarding settings
			for _, key := range []string{"cf_always", "cf_busy", "cf_noanswer", "cf_notregistered"} {
				if v, ok := sourceConfig.Options[key]; ok {
					params[key] = fmt.Sprintf("%v", v)
				}
			}
		case "recording":
			if v, ok := sourceConfig.Options["callrecording"]; ok {
				params["callrecording"] = fmt.Sprintf("%v", v)
			}
		}
	}

	// Apply to all target extensions
	for _, targetID := range targetExtIDs {
		if err := c.UpdateExtension(tenantID, targetID, params); err != nil {
			return fmt.Errorf("failed to update extension %d: %w", targetID, err)
		}
	}

	return nil
}

// GetExtensionByExt finds an extension by its extension number
func (c *Client) GetExtensionByExt(tenantID int, ext string) (int, *Extension, error) {
	extensions, err := c.ListExtensions(tenantID)
	if err != nil {
		return 0, nil, err
	}

	for idStr, e := range extensions {
		if e.Ext == ext {
			id, _ := strconv.Atoi(idStr)
			return id, &e, nil
		}
	}

	return 0, nil, fmt.Errorf("extension %s not found", ext)
}

// CloneExtension clones an extension using PBXware's clone API
func (c *Client) CloneExtension(tenantID int, sourceExt, newExt, newName string) (int, error) {
	params := map[string]string{
		"from_tenant": strconv.Itoa(tenantID),
		"to_tenant":   strconv.Itoa(tenantID),
		"extensions":  sourceExt,
	}

	// Note: PBXware clone API may require different params - adjust as needed
	body, err := c.Request("pbxware.ext.clone", params)
	if err != nil {
		return 0, err
	}

	var result struct {
		Success string `json:"success"`
		ID      int    `json:"id"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		c.debugLog("Clone response: %s", string(body))
	}

	return result.ID, nil
}

// CreateExtensionFromTemplate creates a new extension copying settings from a template
func (c *Client) CreateExtensionFromTemplate(tenantID int, templateExt, newExt, name, email string) (int, error) {
	// Step 1: Create the basic extension
	extID, err := c.CreateExtension(tenantID, newExt, name, email)
	if err != nil {
		return 0, err
	}

	// Step 2: Get template extension config
	templateID, _, err := c.GetExtensionByExt(tenantID, templateExt)
	if err != nil {
		c.debugLog("Template extension %s not found, created basic extension", templateExt)
		return extID, nil // Return success but without template copying
	}

	templateConfig, err := c.GetExtensionConfig(tenantID, templateID)
	if err != nil {
		c.debugLog("Could not get template config: %v", err)
		return extID, nil
	}

	// Step 3: Copy relevant settings from template
	params := make(map[string]string)

	// Copy common settings from template
	copyKeys := []string{
		"voicemail", "vm_password", "cf_always", "cf_busy", "cf_noanswer",
		"callrecording", "dnd", "callwaiting", "callerid_num",
	}

	for _, key := range copyKeys {
		if v, ok := templateConfig.Options[key]; ok && v != nil {
			params[key] = fmt.Sprintf("%v", v)
		}
	}

	if len(params) > 0 {
		if err := c.UpdateExtension(tenantID, extID, params); err != nil {
			c.debugLog("Could not copy template settings: %v", err)
		}
	}

	return extID, nil
}

// CreateExtensionRange creates multiple extensions in a range
func (c *Client) CreateExtensionRange(tenantID int, templateExt string, startExt, endExt int, namePrefix string) ([]int, error) {
	var createdIDs []int

	for ext := startExt; ext <= endExt; ext++ {
		extStr := strconv.Itoa(ext)
		name := fmt.Sprintf("%s %d", namePrefix, ext)
		email := fmt.Sprintf("ext%d@placeholder.local", ext) // Generate placeholder email

		id, err := c.CreateExtensionFromTemplate(tenantID, templateExt, extStr, name, email)
		if err != nil {
			c.debugLog("Failed to create extension %d: %v", ext, err)
			continue
		}
		createdIDs = append(createdIDs, id)
		c.debugLog("Created extension %d (ID: %d)", ext, id)
	}

	return createdIDs, nil
}

// ExtensionImportRow represents a row for CSV import
type ExtensionImportRow struct {
	Ext       string
	FirstName string
	LastName  string
	Email     string
}

// ImportExtensionsFromCSV imports extensions from parsed CSV rows
func (c *Client) ImportExtensionsFromCSV(tenantID int, templateExt string, rows []ExtensionImportRow) ([]int, error) {
	var createdIDs []int

	for _, row := range rows {
		name := row.FirstName
		if row.LastName != "" {
			name = row.FirstName + " " + row.LastName
		}

		id, err := c.CreateExtensionFromTemplate(tenantID, templateExt, row.Ext, name, row.Email)
		if err != nil {
			c.debugLog("Failed to create extension %s: %v", row.Ext, err)
			continue
		}
		createdIDs = append(createdIDs, id)
		c.debugLog("Created extension %s (ID: %d)", row.Ext, id)
	}

	return createdIDs, nil
}
