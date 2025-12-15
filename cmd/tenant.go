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

func init() {
	rootCmd.AddCommand(tenantCmd)
	tenantCmd.AddCommand(tenantListCmd)
	tenantCmd.AddCommand(tenantCreateCmd)

	tenantCreateCmd.Flags().String("name", "", "Company name (required)")
	tenantCreateCmd.Flags().Int("users", 0, "Number of users (required)")
	tenantCreateCmd.Flags().Int("package", 0, "Package ID (optional, creates new if not specified)")
}
