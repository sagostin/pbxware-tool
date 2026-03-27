package client

import (
	"encoding/json"
	"fmt"
)

// Route represents a call route
type Route struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListRoutes returns all routes
func (c *Client) ListRoutes() (map[string]Route, error) {
	body, err := c.Request("pbxware.route.list", nil)
	if err != nil {
		return nil, err
	}

	var routes map[string]Route
	if err := json.Unmarshal(body, &routes); err != nil {
		return nil, fmt.Errorf("failed to parse routes: %w", err)
	}

	return routes, nil
}
