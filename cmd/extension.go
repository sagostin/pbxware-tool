package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"pbx-deploy/internal/client"
)

var extensionCmd = &cobra.Command{
	Use:   "extension",
	Short: "Extension management commands",
}

var extensionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List extensions for a tenant",
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		if tenantID == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant is required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())
		extensions, err := c.ListExtensions(tenantID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tEXT\tNAME\tSTATUS")
		fmt.Fprintln(w, "--\t---\t----\t------")
		for id, e := range extensions {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", id, e.Ext, e.Name, e.Status)
		}
		w.Flush()
	},
}

var extensionCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new extension from template",
	Long: `Create a new extension, optionally copying settings from a template extension.

Examples:
  # Create single extension from template 100
  pbx-deploy extension create --tenant 9 --ext 200 --name "John Doe" --template 100

  # Create dummy extension
  pbx-deploy extension create --tenant 9 --ext 201 --name "Test User"`,
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		ext, _ := cmd.Flags().GetString("ext")
		name, _ := cmd.Flags().GetString("name")
		email, _ := cmd.Flags().GetString("email")
		template, _ := cmd.Flags().GetString("template")

		if tenantID == 0 || ext == "" || name == "" {
			fmt.Fprintln(os.Stderr, "Error: --tenant, --ext, and --name are required")
			os.Exit(1)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		var id int
		var err error

		if template != "" {
			fmt.Printf("Creating extension %s from template %s...\n", ext, template)
			id, err = c.CreateExtensionFromTemplate(tenantID, template, ext, name, email)
		} else {
			fmt.Printf("Creating extension %s...\n", ext)
			id, err = c.CreateExtension(tenantID, ext, name, email)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Extension %s created (ID: %d)\n", ext, id)
	},
}

var extensionCreateRangeCmd = &cobra.Command{
	Use:   "create-range",
	Short: "Create multiple extensions in a range",
	Long: `Create multiple extensions in a numeric range, optionally from a template.

Examples:
  # Create extensions 200-210 from template 100
  pbx-deploy extension create-range --tenant 9 --start 200 --end 210 --template 100

  # Create dummy extensions with custom prefix
  pbx-deploy extension create-range --tenant 9 --start 300 --end 305 --prefix "User"`,
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		startExt, _ := cmd.Flags().GetInt("start")
		endExt, _ := cmd.Flags().GetInt("end")
		template, _ := cmd.Flags().GetString("template")
		prefix, _ := cmd.Flags().GetString("prefix")

		if tenantID == 0 || startExt == 0 || endExt == 0 {
			fmt.Fprintln(os.Stderr, "Error: --tenant, --start, and --end are required")
			os.Exit(1)
		}

		if startExt > endExt {
			fmt.Fprintln(os.Stderr, "Error: --start must be <= --end")
			os.Exit(1)
		}

		if prefix == "" {
			prefix = "Extension"
		}

		if template == "" {
			template = "100"
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		fmt.Printf("Creating extensions %d-%d from template %s...\n", startExt, endExt, template)
		ids, err := c.CreateExtensionRange(tenantID, template, startExt, endExt, prefix)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Created %d extensions\n", len(ids))
	},
}

var extensionImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import extensions from CSV file",
	Long: `Import extensions from a CSV file.

CSV format (with header):
  ext,first_name,last_name,email
  200,John,Doe,john@example.com
  201,Jane,Smith,jane@example.com

Examples:
  pbx-deploy extension import --tenant 9 --file users.csv --template 100`,
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		filePath, _ := cmd.Flags().GetString("file")
		template, _ := cmd.Flags().GetString("template")

		if tenantID == 0 || filePath == "" {
			fmt.Fprintln(os.Stderr, "Error: --tenant and --file are required")
			os.Exit(1)
		}

		if template == "" {
			template = "100"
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

		var rows []client.ExtensionImportRow
		for i, row := range records {
			// Skip header
			if i == 0 && (row[0] == "ext" || row[0] == "extension") {
				continue
			}

			if len(row) < 2 {
				fmt.Fprintf(os.Stderr, "Warning: skipping row %d (insufficient columns)\n", i+1)
				continue
			}

			importRow := client.ExtensionImportRow{
				Ext:       row[0],
				FirstName: row[1],
			}
			if len(row) > 2 {
				importRow.LastName = row[2]
			}
			if len(row) > 3 && row[3] != "" {
				importRow.Email = row[3]
			} else {
				// Generate placeholder email if not provided
				importRow.Email = fmt.Sprintf("ext%s@placeholder.local", row[0])
			}
			rows = append(rows, importRow)
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		fmt.Printf("Importing %d extensions from template %s...\n", len(rows), template)
		ids, err := c.ImportExtensionsFromCSV(tenantID, template, rows)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Imported %d extensions\n", len(ids))
	},
}

var extensionCopySettingsCmd = &cobra.Command{
	Use:   "copy-settings",
	Short: "Copy settings from one extension to others",
	Long: `Copy settings from a source extension to one or more target extensions.

Available settings: voicemail, forwarding, recording`,
	Run: func(cmd *cobra.Command, args []string) {
		tenantID, _ := cmd.Flags().GetInt("tenant")
		fromExt, _ := cmd.Flags().GetInt("from")
		toExts, _ := cmd.Flags().GetString("to")
		settingsStr, _ := cmd.Flags().GetString("settings")

		if tenantID == 0 || fromExt == 0 || toExts == "" {
			fmt.Fprintln(os.Stderr, "Error: --tenant, --from, and --to are required")
			os.Exit(1)
		}

		// Parse target extensions
		var targetIDs []int
		for _, s := range strings.Split(toExts, ",") {
			id, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid extension ID '%s'\n", s)
				os.Exit(1)
			}
			targetIDs = append(targetIDs, id)
		}

		// Parse settings
		settings := strings.Split(settingsStr, ",")
		if len(settings) == 0 || (len(settings) == 1 && settings[0] == "") {
			settings = []string{"voicemail", "forwarding", "recording"}
		}

		c := client.NewClientWithVerbose(GetHost(), GetAPIKey(), IsVerbose())

		fmt.Printf("Copying settings from extension %d to %d extensions...\n", fromExt, len(targetIDs))
		if err := c.CopyExtensionSettings(tenantID, fromExt, targetIDs, settings); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("✓ Settings copied successfully")
	},
}

func init() {
	rootCmd.AddCommand(extensionCmd)
	extensionCmd.AddCommand(extensionListCmd)
	extensionCmd.AddCommand(extensionCreateCmd)
	extensionCmd.AddCommand(extensionCreateRangeCmd)
	extensionCmd.AddCommand(extensionImportCmd)
	extensionCmd.AddCommand(extensionCopySettingsCmd)

	extensionListCmd.Flags().Int("tenant", 0, "Tenant ID (required)")

	extensionCreateCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extensionCreateCmd.Flags().String("ext", "", "Extension number (required)")
	extensionCreateCmd.Flags().String("name", "", "Display name (required)")
	extensionCreateCmd.Flags().String("email", "", "Email address")
	extensionCreateCmd.Flags().String("template", "", "Template extension to copy settings from (e.g., 100)")

	extensionCreateRangeCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extensionCreateRangeCmd.Flags().Int("start", 0, "Start extension number (required)")
	extensionCreateRangeCmd.Flags().Int("end", 0, "End extension number (required)")
	extensionCreateRangeCmd.Flags().String("template", "100", "Template extension to copy settings from")
	extensionCreateRangeCmd.Flags().String("prefix", "Extension", "Name prefix for created extensions")

	extensionImportCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extensionImportCmd.Flags().String("file", "", "CSV file path (required)")
	extensionImportCmd.Flags().String("template", "100", "Template extension to copy settings from")

	extensionCopySettingsCmd.Flags().Int("tenant", 0, "Tenant ID (required)")
	extensionCopySettingsCmd.Flags().Int("from", 0, "Source extension ID (required)")
	extensionCopySettingsCmd.Flags().String("to", "", "Target extension IDs, comma-separated (required)")
	extensionCopySettingsCmd.Flags().String("settings", "", "Settings to copy: voicemail,forwarding,recording (default: all)")
}
