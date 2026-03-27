package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ServicePlan represents a service plan
type ServicePlan struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListServicePlans returns all service plans
func (c *Client) ListServicePlans() (map[string]ServicePlan, error) {
	body, err := c.Request("pbxware.splan.list", nil)
	if err != nil {
		return nil, err
	}

	var plans map[string]ServicePlan
	if err := json.Unmarshal(body, &plans); err != nil {
		return nil, fmt.Errorf("failed to parse service plans: %w", err)
	}

	return plans, nil
}

// GetServicePlanRates returns rates for a service plan
func (c *Client) GetServicePlanRates(planID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.splan.rates", map[string]string{
		"id": strconv.Itoa(planID),
	})
	if err != nil {
		return nil, err
	}

	var rates map[string]interface{}
	if err := json.Unmarshal(body, &rates); err != nil {
		return nil, fmt.Errorf("failed to parse service plan rates: %w", err)
	}

	return rates, nil
}

// ListSMSRates returns SMS rates for a service plan
func (c *Client) ListSMSRates(planID int) (map[string]interface{}, error) {
	body, err := c.Request("pbxware.splan.sms_rates.list", map[string]string{
		"id": strconv.Itoa(planID),
	})
	if err != nil {
		return nil, err
	}

	var rates map[string]interface{}
	if err := json.Unmarshal(body, &rates); err != nil {
		return nil, fmt.Errorf("failed to parse SMS rates: %w", err)
	}

	return rates, nil
}
