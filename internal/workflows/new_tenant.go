package workflows

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"pbx-deploy/internal/client"
)

// NewTenantWorkflow handles creating a new tenant from template
type NewTenantWorkflow struct {
	Client             *client.Client
	TemplateTenantCode string            // Tenant code to copy from (e.g., "700")
	StartingCode       int               // First tenant code to use (default: 701)
	TenantDefaults     map[string]string // Config-driven overrides for non-copyable settings
	DefaultTemplateExt string            // Extension to clone from template tenant (e.g. "100"), empty to skip
	DefaultUA          string            // Default UAD device ID for extensions (e.g. "50" for Generic SIP)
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
			countryID = 38 // Default: Canada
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
	log.Printf("[DEBUG] CreateTenantFull params: name=%q code=%q packageID=%d extLength=%d countryID=%d national=%q international=%q",
		config.CompanyName, nextCode, packageID, extLength, countryID, national, international)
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

	// Step 6: Copy ALL settings from template using blanket copy + skip-list.
	// This ensures every template setting (including undocumented ones like
	// transcription, directory sync, CLIR, dispatchable locations, call quality,
	// 2-step verification, etc.) propagates to the new tenant automatically.
	updateParams := make(map[string]string)

	// Keys that must NOT be copied (set by creation, computed, or identity fields)
	skipKeys := map[string]bool{
		"id": true, "tenant_name": true, "tenant_code": true,
		"tenantcode": true, "package": true, "package_id": true,
		"ext_length": true,
		"national":   true, "international": true,
	}

	// Codec keys in the template JSON use underscores (e.g. "local_codecs")
	// but the API expects no underscores ("localcodecs"). Track them for remapping.
	codecMapping := map[string]string{
		"local_codecs":   "localcodecs",
		"remote_codecs":  "remotecodecs",
		"network_codecs": "networkcodecs",
	}

	for key, val := range templateConfig {
		if skipKeys[key] || val == nil {
			continue
		}

		// Handle codec remapping (underscore → no underscore)
		if apiKey, isCodec := codecMapping[key]; isCodec {
			if arr, ok := val.([]interface{}); ok {
				var codecs []string
				for _, c := range arr {
					codecs = append(codecs, fmt.Sprintf("%v", c))
				}
				if len(codecs) > 0 {
					updateParams[apiKey] = strings.Join(codecs, ":")
				}
			}
			continue
		}

		// Handle generic arrays (colon-separated)
		if arr, ok := val.([]interface{}); ok {
			var items []string
			for _, item := range arr {
				items = append(items, fmt.Sprintf("%v", item))
			}
			if len(items) > 0 {
				updateParams[key] = strings.Join(items, ":")
			}
			continue
		}

		// Handle scalar values
		updateParams[key] = normalizeValue(key, fmt.Sprintf("%v", val))
	}

	// Step 7: Force call groups 1 & 2 for all new tenants
	// Note: PBXware API uses "callgroups" for both call and pickup groups (comma-separated)
	updateParams["callgroups"] = "1,2"

	// Step 8: Set channels based on user count
	updateParams["remote_channels"] = strconv.Itoa(config.UserCount)
	updateParams["local_channels"] = strconv.Itoa(config.UserCount + 5)
	updateParams["conferences"] = strconv.Itoa(config.UserCount + 5)
	updateParams["queues"] = strconv.Itoa(config.UserCount + 5)
	updateParams["auto_attendants"] = strconv.Itoa(config.UserCount + 5)
	updateParams["dahdi"] = "0"

	// Step 9: Apply config-driven overrides for non-copyable settings
	// These take precedence over template values
	for key, val := range w.TenantDefaults {
		if val != "" {
			updateParams[key] = val
			log.Printf("[DEBUG] Config override: %s=%s", key, val)
		}
	}

	if err := w.Client.UpdateTenant(tenantID, updateParams); err != nil {
		return tenantID, fmt.Errorf("tenant created but failed to copy settings: %w", err)
	}

	// Step 10: Copy enabled UADs from template tenant
	log.Printf("[DEBUG] Copying enabled UADs from template tenant %d", templateID)
	if err := w.Client.CopyEnabledUADs(templateID, tenantID); err != nil {
		log.Printf("[DEBUG] Warning: could not copy UADs: %v", err)
	}

	// Step 11: Auto-create default extension from template tenant
	if w.DefaultTemplateExt != "" {
		log.Printf("[DEBUG] Cloning default extension %s from template tenant %s", w.DefaultTemplateExt, templateCode)
		defaultName := fmt.Sprintf("Default User %s", w.DefaultTemplateExt)
		defaultEmail := fmt.Sprintf("ext%s@placeholder.local", w.DefaultTemplateExt)

		// Build device overrides from config
		var devOverrides []client.DeviceOverrides
		if w.DefaultUA != "" {
			devOverrides = append(devOverrides, client.DeviceOverrides{UA: w.DefaultUA})
		}

		extID, err := w.Client.CloneExtensionCrossTenant(
			templateID, tenantID,
			w.DefaultTemplateExt,
			defaultName, defaultEmail,
			devOverrides...,
		)
		if err != nil {
			log.Printf("[DEBUG] Warning: could not clone default extension: %v", err)
		} else {
			log.Printf("[DEBUG] Default extension %s created (ID: %d)", w.DefaultTemplateExt, extID)
		}
	}

	// Step 12: Copy all IVRs from template tenant
	log.Printf("[DEBUG] Copying IVRs from template tenant %d", templateID)
	copied, err := w.Client.CopyAllIVRs(templateID, tenantID)
	if err != nil {
		log.Printf("[DEBUG] Warning: could not copy IVRs: %v", err)
	} else {
		log.Printf("[DEBUG] Copied %d IVRs from template tenant", copied)
	}

	// Step 13: Copy trunk assignments from template tenant
	log.Printf("[DEBUG] Copying trunk assignments from template tenant %d", templateID)
	if err := w.Client.CopyTenantTrunks(templateID, tenantID); err != nil {
		log.Printf("[DEBUG] Warning: could not copy trunk assignments: %v", err)
	} else {
		log.Printf("[DEBUG] Trunk assignments copied from template tenant")
	}

	// Step 14: Copy CLI routing from template tenant
	log.Printf("[DEBUG] Copying CLI routing from template tenant %d", templateID)
	copiedCLI, err := w.Client.CopyTenantCLIRouting(templateID, tenantID)
	if err != nil {
		log.Printf("[DEBUG] Warning: could not copy CLI routing: %v", err)
	} else {
		log.Printf("[DEBUG] Copied %d CLI routing entries from template tenant", copiedCLI)
	}

	// Step 15: Copy all Ring Groups from template tenant
	log.Printf("[DEBUG] Copying Ring Groups from template tenant %d", templateID)
	copiedRG, err := w.Client.CopyAllRingGroups(templateID, tenantID)
	if err != nil {
		log.Printf("[DEBUG] Warning: could not copy Ring Groups: %v", err)
	} else {
		log.Printf("[DEBUG] Copied %d Ring Groups from template tenant", copiedRG)
	}

	// Step 16: Copy all Enhanced Ring Groups (queues) from template tenant
	log.Printf("[DEBUG] Copying Enhanced Ring Groups from template tenant %d", templateID)
	copiedERG, err := w.Client.CopyAllERGs(templateID, tenantID)
	if err != nil {
		log.Printf("[DEBUG] Warning: could not copy ERGs: %v", err)
	} else {
		log.Printf("[DEBUG] Copied %d ERGs from template tenant", copiedERG)
	}

	// Step 17: Copy SMS trunk assignment from template tenant
	log.Printf("[DEBUG] Copying SMS trunk assignment from template tenant %d", templateID)
	if err := w.Client.CopyTenantSMSTrunk(templateID, tenantID); err != nil {
		log.Printf("[DEBUG] Warning: could not copy SMS trunk assignment: %v", err)
	} else {
		log.Printf("[DEBUG] SMS trunk assignment copied from template tenant")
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

// literalFields are fields whose values must be passed through exactly
// as-is from the template config. These fields accept specific string
// constants (not 0/1/2 booleans) that would be corrupted by normalizeValue.
var literalFields = map[string]bool{
	"jbimpl":                      true, // disabled, fixed, adaptive
	"faxformat":                   true, // letter, legal, a4
	"faxfiletype":                 true, // numeric but not boolean
	"recordformat":                true, // wav, gsm, wav49, ogg
	"recording_name_template":     true, // template string
	"ringtonelocal":               true, // ring1, ring2, etc.
	"ringtoneforlocalext":         true, // ring1, ring2, etc.
	"audiolang":                   true, // language code
	"voicemail_localization":      true, // language code
	"audio_language":              true, // language code
	"voice_tz":                    true, // auto, or timezone string
	"timezone":                    true, // timezone string
	"ldap_search_type":            true, // starts_with, contains, etc.
	"currency":                    true, // currency symbol
	"currencypos":                 true, // left, right
	"currency_symbol":             true, // symbol string
	"currency_writing_convention": true, // left, right
	"pai_param_name":              true, // verstat, etc.
	"ring_strategy":               true, // ringall, linear, etc.
	"periodic_announce":           true, // sound file name
	"incoming_options":            true, // tT, r, etc.
	"greeting":                    true, // sound file name
	"pstn_mode":                   true, // various modes
	"email_from":                  true, // email address
	"vm_email_from":               true, // email address
	"es_notification_email":       true, // email address
	"notifyemail":                 true, // email address
	"emergency_email":             true, // email address
	"notification_email":          true, // email address
	"dids_notify_email":           true, // email address
	"channels_email":              true, // email address
	"limit_notify_email":          true, // email address
	"drop_calls_statuses":         true, // status list
}

// normalizeValue converts text values from the template config into
// the numeric values the PBXware API expects (regex: /^(1|0|2)$/).
// Fields in literalFields are passed through unchanged because they
// accept specific string constants, not boolean 0/1/2 values.
func normalizeValue(key, val string) string {
	// Fields that need their literal string value preserved
	if literalFields[key] {
		return val
	}

	switch strings.ToLower(strings.TrimSpace(val)) {
	case "no", "disabled", "not active", "off", "false", "none":
		return "0"
	case "yes", "enabled", "active", "on", "true":
		return "1"
	case "suspended":
		return "2"
	default:
		return val
	}
}
