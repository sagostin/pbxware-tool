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

	// Step 6: Copy additional settings from template
	updateParams := make(map[string]string)

	// Copy all relevant settings from template
	copyKeys := []string{
		// General / system
		"absolutetimeout", "cdrvoicemail",
		"faxformat", "faxfiletype",
		"status", "default_location",
		"recordbeep", "recordformat", "recordlimit",
		"ringtonelocal",
		"didsaveupdatecid",
		"enabletcalls", "disabletcid",
		"tenantcid", "tenant_faxcid",
		"defaultserver",
		"show_advanced",
		// Dialing / emergency
		"area_code",
		"es_ambulance", "es_fire", "es_police",
		"es_notification_email", "emergency_callerid_tenant",
		// Audio / language
		"audiolang",
		// AP credentials
		"apusername", "appassword",
		// Channel limits
		"incominglimit", "outgoinglimit",
		"conch", "quech", "ergch", "aach", "zapch",
		// Notifications / email
		"notifyemail",
		"email_from", "vm_email_from",
		"dids_notify_email", "dids_notify_order",
		// Call park
		"cpark_timeout", "cpark_dial", "cpark_goto",
		// Hot desking
		"hdlockext", "hdlockdevice", "hdlogoutinactive",
		// Presence
		"custompresencetime",
		// Dialing behavior
		"dialed_num_minimum_length",
		"emerg_location_header",
		// PSTN numbering mode
		"pstn_mode", "pstn_national_prefix", "pstn_international_prefix",
		// Contacts
		"max_contacts",
		// Feature flags (numeric toggles)
		"announcetrunks",
		"recordglobal", "recordsilent",
		"mp3_auto_conv",
		"hidecallerid", "allowescallerid",
		"enablecnamlookup", "setcidforgrouphunt",
		"cidmatchdid", "dropanonymous", "forceunknown",
		"hideextnodir",
		"usedynfeatures",
		"nobillingfwd", "cf_call_rating_disable",
		"allowextipauth",
		"voiceskippin",
		"usedefaultcid", "usedidcid",
		"finde164",
		"showdirosc",
		"leavenational",
		"limitsound", "limitemail",
		"hdcheck", "hdautologout",
		// Call groups / pickup groups
		"callgroups", "pickupgroups",
		// Call recording
		"recordcalls", "record_type", "record_hold",
		// Currency
		"currency", "currencypos",
		// gloCOM
		"glocom_dns_srv_lookup", "glocomproxy",
		// Jitter buffer
		"jbimpl", "jbmaxsize", "jbresyncthreshold", "jbtargetextra",
		// LDAP
		"ldap_enabled", "ldap_local_exts", "ldap_hotdesking",
		"ldap_tls", "ldap_password", "ldap_search_type",
		// SSO
		"sso_enforced_tenant",
		// Channel-type limits (not covered by package channel calc)
		"local_channels", "remote_channels",
		"conferences", "queues", "auto_attendants", "dahdi",
	}

	for _, key := range copyKeys {
		if v, ok := templateConfig[key]; ok && v != nil {
			val := fmt.Sprintf("%v", v)
			updateParams[key] = normalizeValue(val)
		}
	}

	// Step 7: Copy codec arrays from template
	// Template JSON uses local_codecs/remote_codecs/network_codecs (with underscores)
	// but the API expects localcodecs/remotecodecs/networkcodecs (no underscores)
	// Codec values are colon-separated per API regex pattern
	codecMapping := map[string]string{
		"local_codecs":   "localcodecs",
		"remote_codecs":  "remotecodecs",
		"network_codecs": "networkcodecs",
	}
	for templateKey, apiKey := range codecMapping {
		if v, ok := templateConfig[templateKey]; ok && v != nil {
			if arr, ok := v.([]interface{}); ok {
				var codecs []string
				for _, c := range arr {
					codecs = append(codecs, fmt.Sprintf("%v", c))
				}
				if len(codecs) > 0 {
					updateParams[apiKey] = strings.Join(codecs, ":")
				}
			}
		}
	}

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

// normalizeValue converts text values from the template config into
// the numeric values the PBXware API expects (regex: /^(1|0|2)$/).
// PBXware is inconsistent – some fields return "yes"/"no", others
// return "0"/"1", and others use full words like "active"/"not active".
func normalizeValue(val string) string {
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
