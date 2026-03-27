package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var licenseCmd = &cobra.Command{
	Use:   "license",
	Short: "License management commands",
}

var licenseRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Refresh the PBXware license from the licensing server",
	Run: func(cmd *cobra.Command, args []string) {
		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		if err := c.RefreshLicense(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ License refreshed successfully")
	},
}

var licenseInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show current license information",
	Run: func(cmd *cobra.Command, args []string) {
		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		info, err := c.GetLicenseInfo()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		for k, v := range info {
			fmt.Printf("  %s: %v\n", k, v)
		}
	},
}

func init() {
	rootCmd.AddCommand(licenseCmd)
	licenseCmd.AddCommand(licenseRefreshCmd)
	licenseCmd.AddCommand(licenseInfoCmd)
}
