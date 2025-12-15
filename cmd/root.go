package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"pbx-deploy/internal/client"
	"pbx-deploy/internal/tui"
)

var (
	cfgFile string
	host    string
	apiKey  string
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "pbx-deploy",
	Short: "PBXware deployment automation tool",
	Long: `A TUI/CLI tool for automating tenant provisioning on Bicom PBXware systems.

Features:
  - Create new tenants from template
  - Clone extensions between tenants
  - Duplicate IVRs, Ring Groups, Voicemail
  - Import DIDs from CSV
  - Copy extension settings`,
	Run: func(cmd *cobra.Command, args []string) {
		runTUI()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pbx-deploy.yaml)")
	rootCmd.PersistentFlags().StringVar(&host, "host", "", "PBXware host")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "PBXware API key")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	viper.BindPFlag("host", rootCmd.PersistentFlags().Lookup("host"))
	viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".pbx-deploy")
	}

	// Environment variables
	viper.SetEnvPrefix("PBX")
	viper.AutomaticEnv()

	// Read config file if present
	if err := viper.ReadInConfig(); err == nil && verbose {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}

// runTUI launches the Bubble Tea TUI application
func runTUI() {
	h := GetHost()
	k := GetAPIKey()

	if h == "" || k == "" {
		fmt.Println("Error: PBX_HOST and PBX_API_KEY must be set")
		fmt.Println("\nSet via environment variables:")
		fmt.Println("  export PBX_HOST=your-pbxware-server.com")
		fmt.Println("  export PBX_API_KEY=your-api-key")
		fmt.Println("\nOr via config file (~/.pbx-deploy.yaml):")
		fmt.Println("  host: your-pbxware-server.com")
		fmt.Println("  api_key: your-api-key")
		os.Exit(1)
	}

	c := client.NewClientWithVerbose(h, k, verbose)
	m := tui.NewMainMenu(c)

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
		os.Exit(1)
	}
}

// GetHost returns the configured PBXware host
func GetHost() string {
	return viper.GetString("host")
}

// GetAPIKey returns the configured API key
func GetAPIKey() string {
	return viper.GetString("api_key")
}

// IsVerbose returns whether verbose mode is enabled
func IsVerbose() bool {
	return verbose
}
