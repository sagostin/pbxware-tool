package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var didCmd = &cobra.Command{
	Use:   "did",
	Short: "DID management commands",
}

var didListCmd = &cobra.Command{
	Use:   "list",
	Short: "List DIDs for a tenant",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		if tenantID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		dids, err := c.ListDIDs(tenantID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNUMBER\tDESTINATION\tSTATUS")
		fmt.Fprintln(w, "--\t------\t-----------\t------")
		for id, d := range dids {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", id, d.Number, d.Ext, d.Status)
		}
		w.Flush()
	},
}

var didImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import DIDs from CSV file",
	Long: `Import DIDs from a CSV file.

CSV format:
  Srv/Tenant-ID,TrunkIDs,DID,DestType,Destination,DID-Disabled,DID-IDs

Example:
  701,99,5551234567,0,100,0,
  701,99,5551234568,0,101,0,`,
	Run: func(cmd *cobra.Command, args []string) {
		filePath, _ := cmd.Flags().GetString("file")
		tenantID, _ := cmd.Flags().GetInt("tenant")

		if filePath == "" {
			fmt.Fprintln(os.Stderr, "Error: --file is required")
			os.Exit(1)
		}

		f, err := os.Open(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()

		reader := csv.NewReader(f)
		records, err := reader.ReadAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading CSV: %v\n", err)
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		imported := 0
		for i, row := range records {
			// Skip header if present
			if i == 0 && row[0] == "Srv/Tenant-ID" {
				continue
			}

			if len(row) < 5 {
				fmt.Fprintf(os.Stderr, "Warning: skipping row %d (insufficient columns)\n", i+1)
				continue
			}

			// Parse row
			tid := tenantID
			if tid == 0 {
				tid, _ = strconv.Atoi(row[0])
			}
			trunkID, _ := strconv.Atoi(row[1])
			did := row[2]
			destType, _ := strconv.Atoi(row[3])
			destination := row[4]

			_, err := c.CreateDID(tid, did, trunkID, destType, destination)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to import %s: %v\n", did, err)
				continue
			}

			imported++
			fmt.Printf("✓ Imported: %s -> %s\n", did, destination)
		}

		fmt.Printf("\n%d DIDs imported successfully\n", imported)
	},
}

func init() {
	rootCmd.AddCommand(didCmd)
	didCmd.AddCommand(didListCmd)
	didCmd.AddCommand(didImportCmd)

	didListCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	didImportCmd.Flags().String("file", "", "CSV file path (required)")
	didImportCmd.Flags().Int("tenant", 0, "Tenant ID (overrides CSV values)")
}
