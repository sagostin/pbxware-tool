package cmd

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var extCmd = &cobra.Command{
	Use:   "ext",
	Short: "Extension management commands",
}

var extListCmd = &cobra.Command{
	Use:   "list",
	Short: "List extensions for a tenant",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		if tenantID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		exts, err := c.ListExtensions(tenantID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tEXT\tNAME\tUA\tSTATUS\tLOCATION")
		fmt.Fprintln(w, "--\t---\t----\t--\t------\t--------")
		for id, e := range exts {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", id, e.Ext, e.Name, e.UAName, e.Status, e.Location)
		}
		w.Flush()
	},
}

var extSSOCmd = &cobra.Command{
	Use:   "sso",
	Short: "Enable SSO on an extension or all extensions in a tenant",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		extID, _ := cmd.Flags().GetInt("id")
		all, _ := cmd.Flags().GetBool("all")

		if tenantID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		if all {
			count, err := c.BulkEnableSSO(tenantID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("✓ Enabled SSO on %d extensions\n", count)
		} else if extID > 0 {
			if err := c.SetExtensionSSO(tenantID, extID, true); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("✓ SSO enabled on extension %d\n", extID)
		} else {
			fmt.Fprintln(os.Stderr, "Error: --id or --all is required")
			os.Exit(1)
		}
	},
}

var extSetUADCmd = &cobra.Command{
	Use:   "set-uad",
	Short: "Change the UAD (phone model) on an extension",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		extID, _ := cmd.Flags().GetInt("id")
		uadID, _ := cmd.Flags().GetString("uad")

		if tenantID == 0 || extID == 0 || uadID == "" {
			fmt.Fprintln(os.Stderr, "Error: --tenant, --id, and --uad are required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		if err := c.SetExtensionUAD(tenantID, extID, uadID); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ UAD updated on extension %d\n", extID)
	},
}

var extAutoProvisionCmd = &cobra.Command{
	Use:   "auto-provision",
	Short: "Enable auto-provisioning on an extension with a MAC address",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		extID, _ := cmd.Flags().GetInt("id")
		mac, _ := cmd.Flags().GetString("mac")
		enable, _ := cmd.Flags().GetBool("enable")

		if tenantID == 0 || extID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant and --id are required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		if err := c.SetExtensionAutoProvision(tenantID, extID, enable, mac); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Auto-provisioning %s on extension %d", map[bool]string{true: "enabled", false: "disabled"}[enable], extID)
		if mac != "" {
			fmt.Printf(" (MAC: %s)", mac)
		}
		fmt.Println()
	},
}

var extDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an extension",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		extID, _ := cmd.Flags().GetInt("id")

		if tenantID == 0 || extID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant and --id are required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		if err := c.DeleteExtension(tenantID, strconv.Itoa(extID)); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Extension %d deleted\n", extID)
	},
}

func init() {
	rootCmd.AddCommand(extCmd)
	extCmd.AddCommand(extListCmd)
	extCmd.AddCommand(extSSOCmd)
	extCmd.AddCommand(extSetUADCmd)
	extCmd.AddCommand(extAutoProvisionCmd)
	extCmd.AddCommand(extDeleteCmd)

	extListCmd.Flags().Int("tenant", 0, "Tenant ID (required)")

	extSSOCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extSSOCmd.Flags().Int("id", 0, "Extension ID")
	extSSOCmd.Flags().Bool("all", false, "Enable SSO on all extensions in the tenant")

	extSetUADCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extSetUADCmd.Flags().Int("id", 0, "Extension ID (required)")
	extSetUADCmd.Flags().String("uad", "", "UAD ID (required)")

	extAutoProvisionCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extAutoProvisionCmd.Flags().Int("id", 0, "Extension ID (required)")
	extAutoProvisionCmd.Flags().String("mac", "", "MAC address")
	extAutoProvisionCmd.Flags().Bool("enable", true, "Enable auto-provisioning")

	extDeleteCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extDeleteCmd.Flags().Int("id", 0, "Extension ID (required)")
}
