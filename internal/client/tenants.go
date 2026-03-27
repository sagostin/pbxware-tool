package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// TenantPackage represents a tenant package configuration
type TenantPackage struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Extensions          int    `json:"ext"`
	Voicemails          int    `json:"voicemail"`
	Queues              int    `json:"queues"`
	IVRs                int    `json:"ivr"`
	Conferences         int    `json:"cf"`
	RingGroups          int    `json:"rgroups"`
	HotDesking          int    `json:"hot_desking"`
	RestrictServicePlan string `json:"restrict_splans"`
	CallRecordings      string `json:"call_recordings"`
	Monitoring          string `json:"monitoring"`
	CallScreening       string `json:"call_screening"`
}

// Tenant represents a tenant
type Tenant struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	TenantCode  string `json:"tenantcode"`
	PackageID   int    `json:"package_id"`
	Package     string `json:"package"`
	ExtLength   int    `json:"ext_length"`
	CountryID   int    `json:"country_id"`
	CountryCode int    `json:"country_code"`
	Status      string `json:"status"`
}

// ListPackages returns all tenant packages
func (c *Client) ListPackages() (map[string]string, error) {
	body, err := c.Request("pbxware.package.list", nil)
	if err != nil {
		return nil, err
	}

	var packages map[string]string
	if err := json.Unmarshal(body, &packages); err != nil {
		return nil, fmt.Errorf("failed to parse packages: %w", err)
	}

	return packages, nil
}

// GetPackageConfig returns configuration for a specific package
func (c *Client) GetPackageConfig(id int) (*TenantPackage, error) {
	body, err := c.Request("pbxware.package.configuration", map[string]string{
		"id": strconv.Itoa(id),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]TenantPackage
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse package config: %w", err)
	}

	for _, pkg := range result {
		pkg.ID = id
		return &pkg, nil
	}

	return nil, fmt.Errorf("package %d not found", id)
}

// CreatePackage creates a new tenant package
func (c *Client) CreatePackage(name string, userCount int) (int, error) {
	params := map[string]string{
		"name":            name,
		"extensions":      strconv.Itoa(userCount),
		"voicemails":      strconv.Itoa(userCount),
		"hot_desking":     strconv.Itoa(userCount),
		"queues":          strconv.Itoa(userCount + 5),
		"ivrs":            strconv.Itoa(userCount + 5),
		"cfs":             strconv.Itoa(userCount + 5),
		"rgroups":         strconv.Itoa(userCount + 5),
		"restrict_splans": "0",
		"call_recordings": "1",
		"monitoring":      "1",
		"call_screening":  "1",
	}

	body, err := c.Request("pbxware.package.add", params)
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

// ListTenants returns all tenants
func (c *Client) ListTenants() (map[string]Tenant, error) {
	body, err := c.Request("pbxware.tenant.list", nil)
	if err != nil {
		return nil, err
	}

	var tenants map[string]Tenant
	if err := json.Unmarshal(body, &tenants); err != nil {
		return nil, fmt.Errorf("failed to parse tenants: %w", err)
	}

	return tenants, nil
}

// GetTenantByCode finds a tenant by its tenant code (vanity code like 700)
// Returns the internal ID and the tenant, or error if not found
func (c *Client) GetTenantByCode(code string) (int, *Tenant, error) {
	tenants, err := c.ListTenants()
	if err != nil {
		return 0, nil, err
	}

	for idStr, t := range tenants {
		if t.TenantCode == code {
			id, _ := strconv.Atoi(idStr)
			return id, &t, nil
		}
	}

	return 0, nil, fmt.Errorf("tenant with code %s not found", code)
}

// GetTenantConfig returns full configuration for a tenant
func (c *Client) GetTenantConfig(id int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.tenant.configuration", map[string]string{
		"id": strconv.Itoa(id),
	})
	if err != nil {
		return nil, err
	}

	// Try to parse as direct object first (API returns flat JSON)
	var config map[string]interface{}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, fmt.Errorf("failed to parse tenant config: %w", err)
	}

	// Check if it's empty or has an error
	if len(config) == 0 {
		return nil, fmt.Errorf("tenant %d not found", id)
	}

	return config, nil
}

// CreateTenant creates a new tenant with basic settings
func (c *Client) CreateTenant(name, code string, packageID, extLength, countryID int) (int, error) {
	return c.CreateTenantFull(name, code, packageID, extLength, countryID, "1", "011")
}

// CreateTenantFull creates a new tenant with all settings from template
func (c *Client) CreateTenantFull(name, code string, packageID, extLength, countryID int, national, international string) (int, error) {
	params := map[string]string{
		"tenant_name":   name,
		"tenant_code":   code,
		"package":       strconv.Itoa(packageID),
		"ext_length":    strconv.Itoa(extLength),
		"country":       strconv.Itoa(countryID),
		"national":      national,
		"international": international,
	}

	body, err := c.Request("pbxware.tenant.add", params)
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

// UpdateTenant updates tenant settings
func (c *Client) UpdateTenant(id int, params map[string]string) error {
	params["id"] = strconv.Itoa(id)
	params["server"] = "1"

	_, err := c.Request("pbxware.tenant.edit", params)
	return err
}

// GetNextTenantCode finds the first available tenant code starting from 701
// If 701, 702, 706 are used, it returns 703 (the first gap)
func (c *Client) GetNextTenantCode() (string, error) {
	tenants, err := c.ListTenants()
	if err != nil {
		return "", err
	}

	// Collect all used codes
	usedCodes := make(map[int]bool)
	for _, t := range tenants {
		code, err := strconv.Atoi(t.TenantCode)
		if err == nil {
			usedCodes[code] = true
		}
	}

	// Find first available code starting from 701
	for code := 701; ; code++ {
		if !usedCodes[code] {
			return strconv.Itoa(code), nil
		}
	}
}

// DeleteTenant deletes a tenant
func (c *Client) DeleteTenant(tenantID int) error {
	_, err := c.Request("pbxware.tenant.delete", map[string]string{
		"id": strconv.Itoa(tenantID),
	})
	return err
}

// TenantTrunkAssignment represents trunk assignment for a tenant
type TenantTrunkAssignment struct {
	Trunks         string `json:"trunks"`
	PrimaryTrunk   string `json:"primary_trunk"`
	SecondaryTrunk string `json:"secondary_trunk"`
	TertiaryTrunk  string `json:"tertiary_trunk"`
	PrimaryEmerg   string `json:"primary_emerg_trunk"`
	SecondaryEmerg string `json:"secondary_emerg_trunk"`
	TertiaryEmerg  string `json:"tertiary_emerg_trunk"`
}

// ListTenantTrunks returns trunk assignments for a tenant
func (c *Client) ListTenantTrunks(tenantID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.tenant.trunks.list", map[string]string{
		"tenant": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse tenant trunks: %w", err)
	}

	return result, nil
}

// SetTenantTrunks assigns trunks to a tenant
func (c *Client) SetTenantTrunks(tenantID int, trunkIDs string, primary, secondary, tertiary, primaryEmerg, secondaryEmerg, tertiaryEmerg string) error {
	params := map[string]string{
		"tenant": strconv.Itoa(tenantID),
		"trunks": trunkIDs,
	}
	if primary != "" {
		params["primary_trunk"] = primary
	}
	if secondary != "" {
		params["secondary_trunk"] = secondary
	}
	if tertiary != "" {
		params["tertiary_trunk"] = tertiary
	}
	if primaryEmerg != "" {
		params["primary_emerg_trunk"] = primaryEmerg
	}
	if secondaryEmerg != "" {
		params["secondary_emerg_trunk"] = secondaryEmerg
	}
	if tertiaryEmerg != "" {
		params["tertiary_emerg_trunk"] = tertiaryEmerg
	}

	_, err := c.Request("pbxware.tenant.trunks.set", params)
	return err
}

// CopyTenantTrunks copies trunk assignments from one tenant to another
func (c *Client) CopyTenantTrunks(fromTenantID, toTenantID int) error {
	// Get source tenant config for trunk assignment fields
	sourceConfig, err := c.GetTenantConfig(fromTenantID)
	if err != nil {
		return fmt.Errorf("failed to get source tenant config: %w", err)
	}

	// Extract trunk-related fields
	getStr := func(key string) string {
		if v, ok := sourceConfig[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
		return ""
	}

	trunkIDs := getStr("trunks")
	if trunkIDs == "" {
		c.debugLog("No trunk assignments found on template tenant %d", fromTenantID)
		return nil
	}

	return c.SetTenantTrunks(
		toTenantID,
		trunkIDs,
		getStr("primary_trunk"),
		getStr("secondary_trunk"),
		getStr("tertiary_trunk"),
		getStr("primary_emerg_trunk"),
		getStr("secondary_emerg_trunk"),
		getStr("tertiary_emerg_trunk"),
	)
}

// CLIRouting represents a CLI (Caller ID) routing entry
type CLIRouting struct {
	ID              int    `json:"id"`
	CallerID        string `json:"callerid"`
	DestType        int    `json:"dest_type"`
	Destination     string `json:"destination"`
	MatchExplicitly int    `json:"matchexplicitly"`
}

// ListTenantCLIRouting lists CLI routing entries for a tenant
func (c *Client) ListTenantCLIRouting(tenantID int) (map[string]CLIRouting, error) {
	body, err := c.Request("pbxware.tenant.clirouting.list", map[string]string{
		"tenant": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var routes map[string]CLIRouting
	if err := json.Unmarshal(body, &routes); err != nil {
		return nil, fmt.Errorf("failed to parse CLI routing: %w", err)
	}

	return routes, nil
}

// AddTenantCLIRouting adds a CLI routing entry
func (c *Client) AddTenantCLIRouting(tenantID int, callerID string, destType int, destination string, matchExplicitly int) (int, error) {
	body, err := c.Request("pbxware.tenant.clirouting.add", map[string]string{
		"tenant":          strconv.Itoa(tenantID),
		"callerid":        callerID,
		"dest_type":       strconv.Itoa(destType),
		"destination":     destination,
		"matchexplicitly": strconv.Itoa(matchExplicitly),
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

// DeleteTenantCLIRouting deletes a CLI routing entry
func (c *Client) DeleteTenantCLIRouting(tenantID, routingID int) error {
	_, err := c.Request("pbxware.tenant.clirouting.delete", map[string]string{
		"tenant":       strconv.Itoa(tenantID),
		"cliroutingid": strconv.Itoa(routingID),
	})
	return err
}

// CopyTenantCLIRouting copies all CLI routing entries from one tenant to another
func (c *Client) CopyTenantCLIRouting(fromTenantID, toTenantID int) (int, error) {
	routes, err := c.ListTenantCLIRouting(fromTenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to list source CLI routing: %w", err)
	}

	copied := 0
	for _, route := range routes {
		_, err := c.AddTenantCLIRouting(toTenantID, route.CallerID, route.DestType, route.Destination, route.MatchExplicitly)
		if err != nil {
			c.debugLog("Warning: failed to copy CLI routing %s: %v", route.CallerID, err)
			continue
		}
		copied++
	}

	c.debugLog("Copied %d/%d CLI routing entries from tenant %d to %d", copied, len(routes), fromTenantID, toTenantID)
	return copied, nil
}
