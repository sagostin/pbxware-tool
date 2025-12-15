package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// DID represents a DID (phone number)
type DID struct {
	ID         int    `json:"id"`
	Number     string `json:"number"`
	Number2    string `json:"number2"`
	Server     string `json:"server"`
	Trunk      string `json:"trunk"`
	Type       string `json:"type"`
	Ext        string `json:"ext"`
	Status     string `json:"status"`
	E164       string `json:"e164"`
	SMSEnabled string `json:"sms_enabled"`
}

// ListDIDs returns all DIDs for a tenant
func (c *Client) ListDIDs(tenantID int) (map[string]DID, error) {
	body, err := c.Request("pbxware.did.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var dids map[string]DID
	if err := json.Unmarshal(body, &dids); err != nil {
		return nil, fmt.Errorf("failed to parse DIDs: %w", err)
	}

	return dids, nil
}

// CreateDID creates a new DID
func (c *Client) CreateDID(tenantID int, number string, trunkID int, destType int, destination string) (int, error) {
	params := map[string]string{
		"server":      strconv.Itoa(tenantID),
		"did":         number,
		"trunk":       strconv.Itoa(trunkID),
		"dest_type":   strconv.Itoa(destType),
		"destination": destination,
	}

	body, err := c.Request("pbxware.did.add", params)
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

// UpdateDID updates a DID
func (c *Client) UpdateDID(tenantID, didID int, params map[string]string) error {
	params["server"] = strconv.Itoa(tenantID)
	params["id"] = strconv.Itoa(didID)

	_, err := c.Request("pbxware.did.edit", params)
	return err
}

// DeleteDID deletes a DID
func (c *Client) DeleteDID(tenantID, didID int) error {
	_, err := c.Request("pbxware.did.delete", map[string]string{
		"server": strconv.Itoa(tenantID),
		"id":     strconv.Itoa(didID),
	})
	return err
}

// DIDImportRow represents a row from DID import CSV
type DIDImportRow struct {
	TenantID    int
	TrunkID     int
	DID         string
	DestType    int
	Destination string
	Disabled    bool
}

// ImportDIDs imports DIDs from a slice of import rows
func (c *Client) ImportDIDs(rows []DIDImportRow) error {
	for _, row := range rows {
		_, err := c.CreateDID(row.TenantID, row.DID, row.TrunkID, row.DestType, row.Destination)
		if err != nil {
			return fmt.Errorf("failed to import DID %s: %w", row.DID, err)
		}
	}
	return nil
}
