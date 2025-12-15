package workflows

import (
	"fmt"
	"strconv"

	"pbx-deploy/internal/client"
)

// NewTenantWorkflow handles creating a new tenant from template
type NewTenantWorkflow struct {
	Client             *client.Client
	TemplateTenantCode string // Tenant code to copy from (e.g., "700")
	StartingCode       int    // First tenant code to use (default: 701)
}

// NewTenantConfig holds the configuration for a new tenant
type NewTenantConfig struct {
	CompanyName string
	UserCount   int
	PackageID   int // 0 = create new package
	ExtLength   int // 0 = copy from template
	CountryID   int // 0 = copy from template
}

// Execute creates a new tenant from template
func (w *NewTenantWorkflow) Execute(config NewTenantConfig) (int, error) {
	// Step 1: Get or create package
	packageID := config.PackageID
	if packageID == 0 {
		// Create a new package based on user count
		pkgName := fmt.Sprintf("Package%d", config.UserCount)
		id, err := w.Client.CreatePackage(pkgName, config.UserCount)
		if err != nil {
			return 0, fmt.Errorf("failed to create package: %w", err)
		}
		packageID = id
	}

	// Step 2: Get next tenant code
	nextCode, err := w.Client.GetNextTenantCode()
	if err != nil {
		return 0, fmt.Errorf("failed to get next tenant code: %w", err)
	}

	// Ensure code is at least StartingCode
	codeNum, _ := strconv.Atoi(nextCode)
	if codeNum < w.StartingCode {
		nextCode = strconv.Itoa(w.StartingCode)
	}

	// Step 3: Get template tenant by CODE (not ID!)
	templateCode := w.TemplateTenantCode
	if templateCode == "" {
		templateCode = "700" // Default template
	}

	templateID, _, err := w.Client.GetTenantByCode(templateCode)
	if err != nil {
		return 0, fmt.Errorf("failed to find template tenant with code %s: %w", templateCode, err)
	}

	templateConfig, err := w.Client.GetTenantConfig(templateID)
	if err != nil {
		return 0, fmt.Errorf("failed to get template tenant config: %w", err)
	}

	// Step 4: Extract settings from template
	extLength := config.ExtLength
	if extLength == 0 {
		if v, ok := templateConfig["ext_length"]; ok {
			switch val := v.(type) {
			case float64:
				extLength = int(val)
			case string:
				extLength, _ = strconv.Atoi(val)
			}
		}
		if extLength == 0 {
			extLength = 3
		}
	}

	countryID := config.CountryID
	if countryID == 0 {
		if v, ok := templateConfig["country"]; ok {
			switch val := v.(type) {
			case float64:
				countryID = int(val)
			case string:
				countryID, _ = strconv.Atoi(val)
			}
		}
		if countryID == 0 {
			countryID = 870 // Default from template
		}
	}

	// Get national/international from template
	national := "1"
	international := "011"
	if v, ok := templateConfig["national"]; ok {
		national = fmt.Sprintf("%v", v)
	}
	if v, ok := templateConfig["international"]; ok {
		international = fmt.Sprintf("%v", v)
	}

	// Step 5: Create tenant with template values
	tenantID, err := w.Client.CreateTenantFull(
		config.CompanyName,
		nextCode,
		packageID,
		extLength,
		countryID,
		national,
		international,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create tenant: %w", err)
	}

	// Step 6: Copy additional settings from template
	updateParams := make(map[string]string)

	// Copy all relevant settings from template
	copyKeys := []string{
		"audiolang", "recordglobal", "recordformat", "mp3_auto_conv",
		"enabletcalls", "usedynfeatures", "callgroups",
		"absolutetimeout", "cdrvoicemail", "faxformat", "faxfiletype",
		"recordbeep", "recordlimit", "didsaveupdatecid",
		"es_ambulance", "es_fire", "es_police",
		"glocom_dns_srv_lookup", "glocomproxy",
	}

	for _, key := range copyKeys {
		if v, ok := templateConfig[key]; ok && v != nil {
			updateParams[key] = fmt.Sprintf("%v", v)
		}
	}

	// Step 7: Set channels based on user count
	updateParams["remote_channels"] = strconv.Itoa(config.UserCount)
	updateParams["local_channels"] = strconv.Itoa(config.UserCount + 5)
	updateParams["conferences"] = strconv.Itoa(config.UserCount + 5)
	updateParams["queues"] = strconv.Itoa(config.UserCount + 5)
	updateParams["auto_attendants"] = strconv.Itoa(config.UserCount + 5)
	updateParams["dahdi"] = "0"

	if err := w.Client.UpdateTenant(tenantID, updateParams); err != nil {
		return tenantID, fmt.Errorf("tenant created but failed to copy settings: %w", err)
	}

	return tenantID, nil
}

// FindOrCreatePackage finds an existing package or creates one matching user count
func (w *NewTenantWorkflow) FindOrCreatePackage(userCount int) (int, error) {
	packages, err := w.Client.ListPackages()
	if err != nil {
		return 0, err
	}

	// Look for existing package with matching name
	targetName := fmt.Sprintf("Package%d", userCount)
	for idStr, name := range packages {
		if name == targetName {
			id, _ := strconv.Atoi(idStr)
			return id, nil
		}
	}

	// Create new package
	return w.Client.CreatePackage(targetName, userCount)
}
