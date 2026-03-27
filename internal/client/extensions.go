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

// GetExtensionRawConfig returns the full raw configuration for an extension as a flat map
func (c *Client) GetExtensionRawConfig(tenantID, extID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.ext.configuration", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(extID),
	})
	if err != nil {
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, fmt.Errorf("failed to parse extension raw config: %w", err)
	}

	if len(config) == 0 {
		return nil, fmt.Errorf("extension %d not found", extID)
	}

	return config, nil
}

// CreateExtension creates a new extension with all required fields
func (c *Client) CreateExtension(tenantID int, ext, name, email string, overrides ...DeviceOverrides) (int, error) {
	// Generate a password that meets PBXware requirements:
	// At least 8 chars, uppercase, lowercase, number, special char (%*!_-)
	secret := fmt.Sprintf("Ext%s_%d!", ext, tenantID)

	// Default UA to Generic SIP (50)
	ua := "50"
	if len(overrides) > 0 && overrides[0].UA != "" {
		ua = overrides[0].UA
	}

	params := map[string]string{
		"server":        strconv.Itoa(tenantID),
		"ext":           ext,
		"name":          name,
		"email":         email,
		"prot":          "sip",                        // Required: protocol
		"status":        "1",                          // Required: active
		"location":      "2",                          // Required: location ID
		"ua":            ua,                           // User agent device
		"secret":        secret,                       // SIP password
		"pin":           fmt.Sprintf("%04s", ext)[:4], // Voicemail PIN (4 digits)
		"incominglimit": "2",                          // Incoming call limit
		"outgoinglimit": "2",                          // Outgoing call limit
		"voicemail":     "1",                          // Enable voicemail
	}

	// Apply optional device overrides
	if len(overrides) > 0 {
		ov := overrides[0]
		if ov.MACAddress != "" {
			params["macaddress"] = ov.MACAddress
		}
		if ov.SerialNum != "" {
			params["sn"] = ov.SerialNum
		}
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
	// Get source extension raw config
	rawConfig, err := c.GetExtensionRawConfig(tenantID, sourceExtID)
	if err != nil {
		return fmt.Errorf("failed to get source extension: %w", err)
	}

	// Build params from source based on selected setting groups
	params := make(map[string]string)

	for _, setting := range settings {
		switch setting {
		case "voicemail":
			for _, key := range []string{"voicemail", "vmailsend", "vmailattach", "vmaildelete",
				"vmailskipinst", "vmailskippin", "vmailsaycid", "vmailreview",
				"vmailoperator", "vmailenvelope", "vmailhidefromdir",
				"vmaildelay", "vmailnrings", "voicemail_timezone", "busyvoicemail"} {
				if v, ok := rawConfig[key]; ok && v != nil {
					params[key] = fmt.Sprintf("%v", v)
				}
			}
		case "forwarding":
			for _, key := range []string{"cf_always", "cf_busy", "cf_noanswer", "cf_notregistered"} {
				if v, ok := rawConfig[key]; ok && v != nil {
					params[key] = fmt.Sprintf("%v", v)
				}
			}
		case "recording":
			for _, key := range []string{"recordcalls", "recordsilent", "record_beep_ext"} {
				if v, ok := rawConfig[key]; ok && v != nil {
					params[key] = fmt.Sprintf("%v", v)
				}
			}
		case "callgroups":
			for _, key := range []string{"callgroup", "pickupgroup"} {
				if v, ok := rawConfig[key]; ok && v != nil {
					params[key] = fmt.Sprintf("%v", v)
				}
			}
		case "all":
			for _, key := range extensionCopyKeys {
				if v, ok := rawConfig[key]; ok && v != nil {
					params[key] = fmt.Sprintf("%v", v)
				}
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

// extensionCopyKeys lists all extension settings that can be copied from a template.
var extensionCopyKeys = []string{
	// Call groups
	"callgroup", "pickupgroup",
	// Device / UAD
	"ua", "location", "autoprovisiong", "dhcp",
	"ua_autoprov", "uad_sipheaders",
	// SIP / Network
	"nat", "canreinvite", "qualify", "dtmfmode", "encryption",
	"directrtpsetup", "max_contacts",
	// Caller ID
	"callingpres", "cid_anon", "cidmatchdid", "dropanonymous",
	"setcallerid", "callerid_num",
	"trustrpid", "sendrpid", "trust_id_outbound",
	"rpid_connectedline", "rpid_update", "pai_header",
	// Dial options
	"ringtime", "incoming_dialoptions", "outgoing_dialoptions",
	"busylevel", "busylevel_incoming",
	"incominglimit", "outgoinglimit",
	// Call recording
	"recordcalls", "recordsilent", "record_beep_ext",
	// Voicemail
	"voicemail", "vmailsend", "vmailattach", "vmaildelete",
	"vmailskipinst", "vmailskippin", "vmailsaycid",
	"vmailreview", "vmailoperator", "vmailenvelope",
	"vmailhidefromdir", "vmaildelay", "vmailnrings", "vmailopext",
	"voicemail_timezone", "vm_greeting_message", "busyvoicemail",
	// Call forwarding
	"cf_always", "cf_busy", "cf_noanswer", "cf_notregistered",
	// Codecs
	"acodecs", "force_codec",
	// Ringtones
	"ringtoneforlocalcalls", "ringtonefortransferredcalls",
	// Trunks
	"primary_trunk", "secondary_trunk", "tertiary_trunk",
	"primary_emerg_trunk", "secondary_emerg_trunk", "tertiary_emerg_trunk",
	// Limits
	"limitenable", "limittype", "softlimit", "hardlimit",
	"limit_notify_play_sound", "limit_notify_send_email",
	// Billing / Rating
	"call_rating", "sms_rating", "cf_call_rating_disable",
	// Paging
	"page", "page_custom",
	// Jitter buffer
	"jbimpl", "jbmaxsize", "jbresyncthreshold", "jbtargetextra",
	// Directory / App visibility
	"show_in_dir", "show_in_app",
	"disable_fax_for_app", "disable_my_dialer_for_app",
	"app_default_client_phone", "app_hide_meeting_icon",
	"max_connected_apps", "ms_teams_presence_sync",
	// Other
	"dnd", "callwaiting", "webrtc", "videosupport", "autoframing",
	"hd_logout_time", "areacode", "pbd_pin", "sso_enabled",
	"user_language", "mailboxes", "additional_config", "override_lcr",
}

// DeviceOverrides holds per-extension device overrides (UAD type, MAC, S/N)
type DeviceOverrides struct {
	UA         string // UAD device ID (e.g., "50" for Generic SIP)
	MACAddress string // 12-char hex MAC address
	SerialNum  string // Device serial number
}

// CreateExtensionFromTemplate creates a new extension copying settings from a template
func (c *Client) CreateExtensionFromTemplate(tenantID int, templateExt, newExt, name, email string) (int, error) {
	// Step 1: Create the basic extension
	extID, err := c.CreateExtension(tenantID, newExt, name, email)
	if err != nil {
		return 0, err
	}

	// Step 2: Get template extension raw config
	templateID, _, err := c.GetExtensionByExt(tenantID, templateExt)
	if err != nil {
		c.debugLog("Template extension %s not found, created basic extension", templateExt)
		return extID, nil
	}

	rawConfig, err := c.GetExtensionRawConfig(tenantID, templateID)
	if err != nil {
		c.debugLog("Could not get template raw config: %v", err)
		return extID, nil
	}

	// Step 3: Copy all relevant settings from template
	params := make(map[string]string)
	for _, key := range extensionCopyKeys {
		if v, ok := rawConfig[key]; ok && v != nil {
			params[key] = fmt.Sprintf("%v", v)
		}
	}

	if len(params) > 0 {
		c.debugLog("Copying %d settings from template ext %s", len(params), templateExt)
		if err := c.UpdateExtension(tenantID, extID, params); err != nil {
			c.debugLog("Could not copy template settings: %v", err)
		}
	}

	return extID, nil
}

// CloneExtensionCrossTenant creates an extension on the target tenant copying all settings from a source extension on another tenant.
// Optional DeviceOverrides can specify UAD type, MAC address, and serial number.
func (c *Client) CloneExtensionCrossTenant(fromTenantID, toTenantID int, sourceExt, newName, newEmail string, overrides ...DeviceOverrides) (int, error) {
	// Get source extension ID and config
	sourceID, _, err := c.GetExtensionByExt(fromTenantID, sourceExt)
	if err != nil {
		return 0, fmt.Errorf("source extension %s not found on tenant %d: %w", sourceExt, fromTenantID, err)
	}

	rawConfig, err := c.GetExtensionRawConfig(fromTenantID, sourceID)
	if err != nil {
		return 0, fmt.Errorf("could not get source extension config: %w", err)
	}

	// Create the extension on the target tenant (with device overrides if provided)
	extID, err := c.CreateExtension(toTenantID, sourceExt, newName, newEmail, overrides...)
	if err != nil {
		return 0, fmt.Errorf("failed to create extension %s on tenant %d: %w", sourceExt, toTenantID, err)
	}

	// Copy all settings from source
	params := make(map[string]string)
	for _, key := range extensionCopyKeys {
		if v, ok := rawConfig[key]; ok && v != nil {
			params[key] = fmt.Sprintf("%v", v)
		}
	}

	// Apply device overrides on top (take precedence over template)
	if len(overrides) > 0 {
		ov := overrides[0]
		if ov.UA != "" {
			params["ua"] = ov.UA
		}
		if ov.MACAddress != "" {
			params["macaddress"] = ov.MACAddress
		}
		if ov.SerialNum != "" {
			params["sn"] = ov.SerialNum
		}
	}

	if len(params) > 0 {
		c.debugLog("Cross-tenant clone: copying %d settings from tenant %d ext %s to tenant %d",
			len(params), fromTenantID, sourceExt, toTenantID)
		if err := c.UpdateExtension(toTenantID, extID, params); err != nil {
			c.debugLog("Warning: extension created but failed to copy some settings: %v", err)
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

// DeleteExtension deletes an extension
func (c *Client) DeleteExtension(tenantID int, extID string) error {
	_, err := c.Request("pbxware.ext.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     extID,
	})
	return err
}

// DeleteVoicemail deletes voicemail for an extension
func (c *Client) DeleteVoicemail(tenantID int, extID string) error {
	_, err := c.Request("pbxware.ext.delete_voicemail", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     extID,
	})
	return err
}

// SetExtensionUAD changes the UAD (phone model) on an extension
func (c *Client) SetExtensionUAD(tenantID, extID int, uadID string) error {
	return c.UpdateExtension(tenantID, extID, map[string]string{
		"ua": uadID,
	})
}

// SetExtensionAutoProvision enables auto-provisioning and sets the MAC address
func (c *Client) SetExtensionAutoProvision(tenantID, extID int, enabled bool, macAddress string) error {
	ap := "0"
	if enabled {
		ap = "1"
	}
	params := map[string]string{
		"autoprovision": ap,
	}
	if macAddress != "" {
		params["macaddress"] = macAddress
	}
	return c.UpdateExtension(tenantID, extID, params)
}

// SetExtensionSSO enables or disables SSO on an extension
func (c *Client) SetExtensionSSO(tenantID, extID int, enabled bool) error {
	sso := "0"
	if enabled {
		sso = "1"
	}
	return c.UpdateExtension(tenantID, extID, map[string]string{
		"sso_enabled": sso,
	})
}

// SetExtensionCallerID sets the caller ID on an extension
func (c *Client) SetExtensionCallerID(tenantID, extID int, callerID string) error {
	return c.UpdateExtension(tenantID, extID, map[string]string{
		"callerid": callerID,
	})
}

// SetExtensionServicePlan assigns a service plan to an extension
func (c *Client) SetExtensionServicePlan(tenantID, extID int, planID string) error {
	return c.UpdateExtension(tenantID, extID, map[string]string{
		"service_plan": planID,
	})
}

// GetExtensionEditions returns editions & modules config for an extension
func (c *Client) GetExtensionEditions(tenantID, extID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.ext.editions_modules.configuration", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(extID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse editions config: %w", err)
	}

	return result, nil
}

// SetExtensionEditions sets editions & modules for an extension
func (c *Client) SetExtensionEditions(tenantID, extID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(extID)

	_, err := c.Request("pbxware.ext.editions_modules.set", params)
	return err
}

// BulkEnableSSO enables SSO on all extensions in a tenant
func (c *Client) BulkEnableSSO(tenantID int) (int, error) {
	exts, err := c.ListExtensions(tenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list extensions: %w", err)
	}

	enabled := 0
	for idStr := range exts {
		id, _ := strconv.Atoi(idStr)
		if err := c.SetExtensionSSO(tenantID, id, true); err != nil {
			c.debugLog("Warning: failed to enable SSO on ext %s: %v", idStr, err)
			continue
		}
		enabled++
	}

	c.debugLog("Enabled SSO on %d/%d extensions in tenant %d", enabled, len(exts), tenantID)
	return enabled, nil
}
