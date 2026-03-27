package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var trunkCmd = &cobra.Command{
	Use:   "trunk",
	Short: "Trunk management commands",
}

var trunkListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all trunks",
	Run: func(cmd *cobra.Command, args []string) {
		serverID, _ := cmd.Flags().GetInt("server")

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		trunks, err := c.ListTrunks(serverID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tHOST\tTYPE\tSTATUS")
		fmt.Fprintln(w, "--\t----\t----\t----\t------")
		for id, t := range trunks {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", id, t.Name, t.Host, t.Type, t.Status)
		}
		w.Flush()
	},
}

var trunkConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Show trunk configuration",
	Run: func(cmd *cobra.Command, args []string) {
		serverID, _ := cmd.Flags().GetInt("server")
		trunkID, _ := cmd.Flags().GetString("id")

		if trunkID == "" {
			fmt.Fprintln(os.Stderr, "Error: --id is required")
			os.Exit(1)
		}

		if serverID == 0 {
			serverID = 1
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		config, err := c.GetTrunkConfig(serverID, trunkID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for k, v := range config {
			fmt.Fprintf(w, "%s\t%v\n", k, v)
		}
		w.Flush()
	},
}

var trunkDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a trunk",
	Run: func(cmd *cobra.Command, args []string) {
		trunkID, _ := cmd.Flags().GetString("id")

		if trunkID == "" {
			fmt.Fprintln(os.Stderr, "Error: --id is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		if err := c.DeleteTrunk(trunkID); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Trunk %s deleted\n", trunkID)
	},
}

var trunkProvidersCmd = &cobra.Command{
	Use:   "providers",
	Short: "List available SIP trunk providers",
	Run: func(cmd *cobra.Command, args []string) {
		serverID, _ := cmd.Flags().GetInt("server")

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		providers, err := c.ListProviders(serverID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME")
		fmt.Fprintln(w, "--\t----")
		for id, p := range providers {
			fmt.Fprintf(w, "%s\t%s\n", id, p.Name)
		}
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(trunkCmd)
	trunkCmd.AddCommand(trunkListCmd)
	trunkCmd.AddCommand(trunkConfigCmd)
	trunkCmd.AddCommand(trunkDeleteCmd)
	trunkCmd.AddCommand(trunkProvidersCmd)

	trunkListCmd.Flags().Int("server", 0, "Server/tenant ID to filter by")

	trunkConfigCmd.Flags().Int("server", 1, "Server/tenant ID")
	trunkConfigCmd.Flags().String("id", "", "Trunk ID (required)")

	trunkDeleteCmd.Flags().String("id", "", "Trunk ID (required)")

	trunkProvidersCmd.Flags().Int("server", 0, "Server/tenant ID")
}
