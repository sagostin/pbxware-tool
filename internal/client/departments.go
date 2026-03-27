package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Department represents a department
type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListDepartments returns all departments for a tenant
func (c *Client) ListDepartments(tenantID int) (map[string]Department, error) {
	params := map[string]string{}
	if tenantID > 0 {
		params["server"] = strconv.Itoa(tenantID)
	}

	body, err := c.Request("pbxware.department.list", params)
	if err != nil {
		return nil, err
	}

	var departments map[string]Department
	if err := json.Unmarshal(body, &departments); err != nil {
		return nil, fmt.Errorf("failed to parse departments: %w", err)
	}

	return departments, nil
}
