package client

import (
	"encoding/json"
	"fmt"
)

// LicenseInfo represents license information
type LicenseInfo struct {
	Total     int    `json:"total"`
	Used      int    `json:"used"`
	Available int    `json:"available"`
	Status    string `json:"status"`
}

// RefreshLicense triggers a license refresh from the licensing server
func (c *Client) RefreshLicense() error {
	_, err := c.Request("pbxware.license.refresh", nil)
	if err != nil {
		return fmt.Errorf("failed to refresh license: %w", err)
	}
	c.debugLog("License refresh triggered")
	return nil
}

// GetLicenseInfo returns current license information
func (c *Client) GetLicenseInfo() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.license.info", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse license info: %w", err)
	}

	return result, nil
}

// GetLicenseLastRefreshed returns when the license was last refreshed
func (c *Client) GetLicenseLastRefreshed() (map[string]interface{}, error) {
	body, err := c.Request("pbxware.license.last_refreshed", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse last refreshed: %w", err)
	}

	return result, nil
}
