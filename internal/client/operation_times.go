package client

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// OperationTime represents operation time configuration for an object.
// Used for DIDs, IVRs, ERGs, Queues, Routes, Dial Groups, and Servers.
type OperationTime struct {
	Status          string              `json:"status"` // on, off, inherit
	Greeting        string              `json:"greeting"`
	DefaultDestExt  string              `json:"default_dest_ext"`
	DefaultDestIsVM string              `json:"default_dest_is_vm"` // yes, no
	ClosedDates     []ClosedDate        `json:"closed_dates"`
	OpenDays        []OpenDay           `json:"open_days"`
	CustomDests     []CustomDestination `json:"custom_destinations"`
}

// ClosedDate represents a holiday/closed date entry
type ClosedDate struct {
	Description string `json:"desc"`
	Destination string `json:"dest"`
	DateFrom    string `json:"date_from"`
	DateTo      string `json:"date_to"`
	TimeFrom    string `json:"time_from"`
	TimeTo      string `json:"time_to"`
}

// OpenDay represents a business hours entry
type OpenDay struct {
	Description string `json:"desc"`
	Days        string `json:"days"` // comma-separated: mon,tue,wed,thu,fri
	TimeFrom    string `json:"time_from"`
	TimeTo      string `json:"time_to"`
}

// CustomDestination represents a custom routing for specific times
type CustomDestination struct {
	Destination string `json:"dest"`
	IsOpen      string `json:"is_open"` // yes, no
	Days        string `json:"days"`
	TimeFrom    string `json:"time_from"`
	TimeTo      string `json:"time_to"`
}

// otActions maps object type to the API action prefix
var otActions = map[string]string{
	"did":        "pbxware.otimes.did",
	"ivr":        "pbxware.otimes.ivr",
	"erg":        "pbxware.otimes.erg",
	"queue":      "pbxware.otimes.queues",
	"route":      "pbxware.otimes.routes",
	"dial_group": "pbxware.otimes.dial_group",
	"server":     "pbxware.otimes.servers",
}

// ListOperationTimes returns operation times for an object
func (c *Client) ListOperationTimes(objectType string, tenantID int, objectID int) (map[string]interface{}, error) {
	prefix, ok := otActions[objectType]
	if !ok {
		return nil, fmt.Errorf("unknown operation time type: %s", objectType)
	}

	params := map[string]string{
		"server": strconv.Itoa(tenantID),
	}
	if objectType != "server" && objectID > 0 {
		params["id"] = strconv.Itoa(objectID)
	}

	body, err := c.Request(prefix+".list", params)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse operation times: %w", err)
	}

	return result, nil
}

// SetOperationTimes sets operation times for an object
func (c *Client) SetOperationTimes(objectType string, tenantID int, objectID int, ot OperationTime) error {
	prefix, ok := otActions[objectType]
	if !ok {
		return fmt.Errorf("unknown operation time type: %s", objectType)
	}

	params := map[string]string{
		"server": strconv.Itoa(tenantID),
		"status": ot.Status,
	}
	if objectType != "server" && objectID > 0 {
		params["id"] = strconv.Itoa(objectID)
	}
	if ot.Greeting != "" {
		params["greeting"] = ot.Greeting
	}
	if ot.DefaultDestExt != "" {
		params["default_dest_ext"] = ot.DefaultDestExt
	}
	if ot.DefaultDestIsVM != "" {
		params["default_dest_is_vm"] = ot.DefaultDestIsVM
	}

	// Serialize closed dates arrays
	if len(ot.ClosedDates) > 0 {
		var descs, dests, dateFroms, dateTos, timeFroms, timeTos []string
		for _, cd := range ot.ClosedDates {
			descs = append(descs, cd.Description)
			dests = append(dests, cd.Destination)
			dateFroms = append(dateFroms, cd.DateFrom)
			dateTos = append(dateTos, cd.DateTo)
			timeFroms = append(timeFroms, cd.TimeFrom)
			timeTos = append(timeTos, cd.TimeTo)
		}
		params["closed_dates_desc[]"] = strings.Join(descs, ",")
		params["closed_dates_dest[]"] = strings.Join(dests, ",")
		params["closed_dates_date_from[]"] = strings.Join(dateFroms, ",")
		params["closed_dates_date_to[]"] = strings.Join(dateTos, ",")
		params["closed_dates_time_from[]"] = strings.Join(timeFroms, ",")
		params["closed_dates_time_to[]"] = strings.Join(timeTos, ",")
	}

	// Serialize open days arrays
	if len(ot.OpenDays) > 0 {
		var descs, days, timeFroms, timeTos []string
		for _, od := range ot.OpenDays {
			descs = append(descs, od.Description)
			days = append(days, od.Days)
			timeFroms = append(timeFroms, od.TimeFrom)
			timeTos = append(timeTos, od.TimeTo)
		}
		params["open_days_desc[]"] = strings.Join(descs, ",")
		params["open_days[]"] = strings.Join(days, ",")
		params["open_days_time_from[]"] = strings.Join(timeFroms, ",")
		params["open_days_time_to[]"] = strings.Join(timeTos, ",")
	}

	// Serialize custom destinations arrays
	if len(ot.CustomDests) > 0 {
		var dests, isOpens, days, timeFroms, timeTos []string
		for _, cd := range ot.CustomDests {
			dests = append(dests, cd.Destination)
			isOpens = append(isOpens, cd.IsOpen)
			days = append(days, cd.Days)
			timeFroms = append(timeFroms, cd.TimeFrom)
			timeTos = append(timeTos, cd.TimeTo)
		}
		params["custom_destinations_dest[]"] = strings.Join(dests, ",")
		params["custom_destinations_is_open[]"] = strings.Join(isOpens, ",")
		params["custom_destinations_days[]"] = strings.Join(days, ",")
		params["custom_destinations_time_from[]"] = strings.Join(timeFroms, ",")
		params["custom_destinations_time_to[]"] = strings.Join(timeTos, ",")
	}

	_, err := c.Request(prefix+".set", params)
	return err
}

// CopyOperationTimes copies operation times from one object to another (same type)
func (c *Client) CopyOperationTimes(objectType string, fromTenantID, fromObjectID, toTenantID, toObjectID int) error {
	otData, err := c.ListOperationTimes(objectType, fromTenantID, fromObjectID)
	if err != nil {
		return fmt.Errorf("failed to read source operation times: %w", err)
	}

	// Convert raw OT data to structured form
	ot := OperationTime{
		Status: fmt.Sprintf("%v", otData["status"]),
	}
	if v, ok := otData["greeting"]; ok {
		ot.Greeting = fmt.Sprintf("%v", v)
	}
	if v, ok := otData["default_dest_ext"]; ok {
		ot.DefaultDestExt = fmt.Sprintf("%v", v)
	}
	if v, ok := otData["default_dest_is_vm"]; ok {
		ot.DefaultDestIsVM = fmt.Sprintf("%v", v)
	}

	// Parse closed dates if present
	if cdRaw, ok := otData["closed_dates"]; ok {
		if cdList, ok := cdRaw.([]interface{}); ok {
			for _, item := range cdList {
				if m, ok := item.(map[string]interface{}); ok {
					ot.ClosedDates = append(ot.ClosedDates, ClosedDate{
						Description: fmt.Sprintf("%v", m["desc"]),
						Destination: fmt.Sprintf("%v", m["dest"]),
						DateFrom:    fmt.Sprintf("%v", m["date_from"]),
						DateTo:      fmt.Sprintf("%v", m["date_to"]),
						TimeFrom:    fmt.Sprintf("%v", m["time_from"]),
						TimeTo:      fmt.Sprintf("%v", m["time_to"]),
					})
				}
			}
		}
	}

	// Parse open days if present
	if odRaw, ok := otData["open_days"]; ok {
		if odList, ok := odRaw.([]interface{}); ok {
			for _, item := range odList {
				if m, ok := item.(map[string]interface{}); ok {
					ot.OpenDays = append(ot.OpenDays, OpenDay{
						Description: fmt.Sprintf("%v", m["desc"]),
						Days:        fmt.Sprintf("%v", m["days"]),
						TimeFrom:    fmt.Sprintf("%v", m["time_from"]),
						TimeTo:      fmt.Sprintf("%v", m["time_to"]),
					})
				}
			}
		}
	}

	return c.SetOperationTimes(objectType, toTenantID, toObjectID, ot)
}
