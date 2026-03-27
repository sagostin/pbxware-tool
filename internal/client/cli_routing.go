package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// DIDCLIRouting represents a DID-level CLI routing entry
type DIDCLIRouting struct {
	ID              int    `json:"id"`
	CallerID        string `json:"callerid"`
	DestType        int    `json:"dest_type"`
	Destination     string `json:"destination"`
	MatchExplicitly int    `json:"matchexplicitly"`
}

// ListDIDCLIRouting lists CLI routing entries for a DID
func (c *Client) ListDIDCLIRouting(tenantID int) (map[string]DIDCLIRouting, error) {
	body, err := c.Request("pbxware.did.clirouting.list", map[string]string{
		"server": strconv.Itoa(tenantID),
	})
	if err != nil {
		return nil, err
	}

	var routes map[string]DIDCLIRouting
	if err := json.Unmarshal(body, &routes); err != nil {
		return nil, fmt.Errorf("failed to parse DID CLI routing: %w", err)
	}

	return routes, nil
}

// AddDIDCLIRouting adds a CLI routing entry to a DID
func (c *Client) AddDIDCLIRouting(tenantID int, callerID string, destType int, destination string, matchExplicitly int) (int, error) {
	body, err := c.Request("pbxware.did.clirouting.add", map[string]string{
		"server":          strconv.Itoa(tenantID),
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

// EditDIDCLIRouting edits a CLI routing entry
func (c *Client) EditDIDCLIRouting(tenantID, routingID int, callerID string, destType int, destination string, matchExplicitly int) error {
	_, err := c.Request("pbxware.did.clirouting.edit", map[string]string{
		"server":          strconv.Itoa(tenantID),
		"cliroutingid":    strconv.Itoa(routingID),
		"callerid":        callerID,
		"dest_type":       strconv.Itoa(destType),
		"destination":     destination,
		"matchexplicitly": strconv.Itoa(matchExplicitly),
	})
	return err
}

// DeleteDIDCLIRouting deletes a DID CLI routing entry
func (c *Client) DeleteDIDCLIRouting(tenantID, routingID int) error {
	_, err := c.Request("pbxware.did.clirouting.delete", map[string]string{
		"server":       strconv.Itoa(tenantID),
		"cliroutingid": strconv.Itoa(routingID),
	})
	return err
}
