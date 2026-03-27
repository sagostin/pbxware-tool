package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var tenantCmd = &cobra.Command{
	Use:   "tenant",
	Short: "Tenant management commands",
}

var tenantListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tenants",
	Run: func(cmd *cobra.Command, args []string) {
		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		tenants, err := c.ListTenants()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tCODE\tPACKAGE\tSTATUS")
		fmt.Fprintln(w, "--\t----\t----\t-------\t------")
		for id, t := range tenants {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", id, t.Name, t.TenantCode, t.Package, t.Status)
		}
		w.Flush()
	},
}

var tenantCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new tenant",
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		users, _ := cmd.Flags().GetInt("users")
		packageID, _ := cmd.Flags().GetInt("package")

		if name == "" || users == 0 {
			fmt.Fprintln(os.Stderr, "Error: --name and --users are required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		// Get next tenant code
		code, err := c.GetNextTenantCode()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting tenant code: %v\n", err)
			os.Exit(1)
		}

		// Create or find package
		if packageID == 0 {
			pkgName := fmt.Sprintf("Package%d", users)
			packageID, err = c.CreatePackage(pkgName, users)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating package: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Created package: %s (ID: %d)\n", pkgName, packageID)
		}

		// Create tenant
		tenantID, err := c.CreateTenant(name, code, packageID, 3, 135)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating tenant: %v\n", err)
			os.Exit(1)
		}

		// Update channels based on user count
		params := map[string]string{
			"remote_channels": fmt.Sprintf("%d", users),
			"local_channels":  fmt.Sprintf("%d", users+5),
			"conferences":     fmt.Sprintf("%d", users+5),
			"queues":          fmt.Sprintf("%d", users+5),
			"auto_attendants": fmt.Sprintf("%d", users+5),
			"dahdi":           "0",
		}
		if err := c.UpdateTenant(tenantID, params); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: tenant created but failed to set channels: %v\n", err)
		}

		fmt.Printf("✓ Tenant created successfully!\n")
		fmt.Printf("  ID: %d\n", tenantID)
		fmt.Printf("  Code: %s\n", code)
		fmt.Printf("  Name: %s\n", name)
	},
}

var tenantTestFieldsCmd = &cobra.Command{
	Use:   "test-fields",
	Short: "Test which undocumented field names the API accepts on tenant.edit",
	Long: `Sends individual field=value pairs to tenant.edit and reports which
the API accepts (success) vs which it rejects (error). Useful for discovering
which web-portal-only field names work through the REST API.`,
	Run: func(cmd *cobra.Command, args []string) {
		tid, _ := cmd.Flags().GetInt("tenant")
		if tid == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), true) // always verbose

		// Ghost fields: test with web-portal-style "yes"/"no" values
		// The web UI sends "yes"/"no" in form data, not "1"/"0".
		// We also test no-underscore variants of each field name.
		testPairs := []struct {
			Name  string
			Value string
		}{
			// ── Transcription ──
			{"tr_enable", "yes"},
			{"tr_enable", "1"},
			{"trenable", "yes"},
			{"trenable", "1"},
			// Transcription default
			{"tr_default", "yes"},
			{"tr_default", "1"},
			{"trdefault", "yes"},
			{"trdefault", "1"},
			// ── Directory sync ──
			{"enable_dsm", "yes"},
			{"enable_dsm", "1"},
			{"enabledsm", "yes"},
			{"enabledsm", "1"},
			// ── CLIR / Hide IP ──
			{"hide_ip_address", "yes"},
			{"hide_ip_address", "1"},
			{"hideipaddress", "yes"},
			{"hideipaddress", "1"},
			// ── Trunk IP visibility ──
			{"show_trunks_ip_address", "yes"},
			{"show_trunks_ip_address", "1"},
			{"showtrunksipaddress", "yes"},
			{"showtrunksipaddress", "1"},
			// ── DND paging ──
			{"page_dnd_enabled", "no"},
			{"page_dnd_enabled", "0"},
			{"pagedndenabled", "no"},
			{"pagedndenabled", "0"},
			// ── ECN ──
			{"ecn_enable", "yes"},
			{"ecn_enable", "1"},
			{"ecnenable", "yes"},
			{"ecnenable", "1"},
			// ── TTS ──
			{"enable_tts", "yes"},
			{"enable_tts", "no"},
			{"enabletts", "yes"},
			{"enabletts", "no"},
			// ── STIR/SHAKEN ──
			{"stir_shaken_call_filtering", "yes"},
			{"stir_shaken_call_filtering", "no"},
			{"stirshakencallfiltering", "yes"},
			{"stirshakencallfiltering", "no"},
			// ── PAI header ──
			{"pass_pai_header", "yes"},
			{"pass_pai_header", "no"},
			{"passpaiheader", "yes"},
			{"passpaiheader", "no"},
			// ── Fields from web portal that use "yes"/"no" exclusively ──
			{"tenant_callerid_local", "yes"},
			{"tenant_callerid_local_dids", "no"},
			{"map_e164", "no"},
			{"recordglobal", "no"},
			{"recordsilent", "yes"},
			{"show_dir_osc", "yes"},
			{"setcidforgrouphunt", "yes"},
			{"use_dyn_features", "yes"},
			{"forwarding_billing_disable", "no"},
			{"allow_ext_ip_auth", "no"},
			{"voice_skip_pin", "no"},
			{"hd_attempts_check", "no"},
			{"hidecallerid", "no"},
			{"allowescallerid", "no"},
			{"enablecnamlookup", "no"},
			{"dropanonymous", "no"}, // web sends "no" not "0"
			{"force_unknown", "no"},
			{"cidmatchdid", "no"},
			{"tenant_calls_enabled", "no"},
			{"limit_notify_play_sound", "no"},
			{"limit_notify_send_email", "no"},
		}

		fmt.Printf("Testing %d field variants against tenant %d...\n\n", len(testPairs), tid)
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "FIELD\tVALUE\tRESULT")
		fmt.Fprintln(w, "-----\t-----\t------")

		for _, tp := range testPairs {
			params := map[string]string{
				tp.Name: tp.Value,
			}
			err := c.UpdateTenant(tid, params)
			if err != nil {
				fmt.Fprintf(w, "%s\t%s\t❌ %v\n", tp.Name, tp.Value, err)
			} else {
				fmt.Fprintf(w, "%s\t%s\t✅ accepted\n", tp.Name, tp.Value)
			}
		}
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(tenantCmd)
	tenantCmd.AddCommand(tenantListCmd)
	tenantCmd.AddCommand(tenantCreateCmd)
	tenantCmd.AddCommand(tenantTestFieldsCmd)

	tenantCreateCmd.Flags().String("name", "", "Company name (required)")
	tenantCreateCmd.Flags().Int("users", 0, "Number of users (required)")
	tenantCreateCmd.Flags().Int("package", 0, "Package ID (optional, creates new if not specified)")

	tenantTestFieldsCmd.Flags().Int("tenant", 0, "Tenant ID to test against (required)")
}
