package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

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

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is config.yaml next to the binary)")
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
		// Primary: look next to the binary
		exePath, err := os.Executable()
		if err == nil {
			viper.AddConfigPath(filepath.Dir(exePath))
		}

		// Fallback: look in $HOME
		if home, err := os.UserHomeDir(); err == nil {
			viper.AddConfigPath(home)
		}

		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Environment variables
	viper.SetEnvPrefix("PBX")
	viper.AutomaticEnv()

	// Read config file if present
	if err := viper.ReadInConfig(); err == nil && verbose {
		log.Println("Using config file:", viper.ConfigFileUsed())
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
		fmt.Println("\nOr via config file (config.yaml next to binary):")
		fmt.Println("  host: your-pbxware-server.com")
		fmt.Println("  api_key: your-api-key")
		os.Exit(1)
	}

	c := client.NewClientWithVerbose(h, k, verbose)

	// Redirect all log output to a file next to the binary to avoid corrupting the TUI
	exePath, err := os.Executable()
	if err != nil {
		exePath = "."
	}
	logPath := filepath.Join(filepath.Dir(exePath), "pbx-deploy.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		defer logFile.Close()
		log.SetOutput(logFile)
		c.LogWriter = logFile
	}

	m := tui.NewMainMenu(tui.TUIConfig{
		Client:             c,
		TenantDefaults:     GetTenantDefaults(),
		DefaultTemplateExt: GetDefaultTemplateExt(),
		DefaultUA:          GetDefaultUA(),
	})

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

// GetTenantDefaults returns non-copyable tenant settings from config
func GetTenantDefaults() map[string]string {
	defaults := make(map[string]string)
	sub := viper.GetStringMapString("tenant_defaults")
	for k, v := range sub {
		if v != "" {
			defaults[k] = v
		}
	}
	return defaults
}

// GetDefaultTemplateExt returns the template extension to auto-clone into new tenants
func GetDefaultTemplateExt() string {
	ext := viper.GetString("default_template_extension")
	if ext == "" {
		ext = "100" // Default
	}
	return ext
}

// GetDefaultUA returns the default UAD device ID for new extensions
func GetDefaultUA() string {
	return viper.GetString("default_ua")
}
