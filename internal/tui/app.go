package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"pbx-deploy/internal/client"
	"pbx-deploy/internal/workflows"
)

var (
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	blurredStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

// TUIConfig carries shared config through all TUI models so context
// is never lost when navigating back to the main menu.
type TUIConfig struct {
	Client             *client.Client
	TenantDefaults     map[string]string
	DefaultTemplateExt string
	DefaultUA          string
}

// MainMenu is the main TUI menu
type MainMenu struct {
	choices  []string
	cursor   int
	cfg      TUIConfig
	quitting bool
}

// NewMainMenu creates a new main menu
func NewMainMenu(cfg TUIConfig) MainMenu {
	return MainMenu{
		choices: []string{
			"Create New Tenant",
			"Extension Management",
			"Duplicate Object (IVR/ERG/Voicemail)",
			"Copy Extension Settings",
			"Import DIDs",
			"List Tenants",
			"Trunk Management",
			"License Refresh",
			"Bulk Enable SSO",
			"System Dashboard",
			"Exit",
		},
		cfg: cfg,
	}
}

func (m MainMenu) Init() tea.Cmd {
	return nil
}

func (m MainMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			switch m.cursor {
			case 0: // Create New Tenant
				wizard := NewTenantWizard(m.cfg)
				return wizard, wizard.Init()
			case 1: // Extension Management
				return NewExtensionMenu(m.cfg), nil
			case 2: // Duplicate Object
				return NewDuplicateMenu(m.cfg), nil
			case 3: // Copy Extension Settings
				wizard := NewCopySettingsWizard(m.cfg)
				return wizard, wizard.Init()
			case 4: // Import DIDs
				wizard := NewDIDImportWizard(m.cfg)
				return wizard, wizard.Init()
			case 5: // List Tenants
				view := NewTenantListView(m.cfg)
				return view, view.Init()
			case 6: // Trunk Management
				wizard := NewTrunkListView(m.cfg)
				return wizard, wizard.Init()
			case 7: // License Refresh
				wizard := NewLicenseRefreshView(m.cfg)
				return wizard, wizard.Init()
			case 8: // Bulk Enable SSO
				wizard := NewBulkSSOWizard(m.cfg)
				return wizard, wizard.Init()
			case 9: // System Dashboard
				wizard := NewDashboardView(m.cfg)
				return wizard, wizard.Init()
			case 10: // Exit
				m.quitting = true
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m MainMenu) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	s := titleStyle.Render("PBXware Deployment Tool") + "\n\n"

	for i, choice := range m.choices {
		cursor := "  "
		style := blurredStyle
		if m.cursor == i {
			cursor = "> "
			style = focusedStyle
		}
		s += cursor + style.Render(choice) + "\n"
	}

	s += "\n" + helpStyle.Render("↑/↓: navigate • enter: select • q: quit")
	return s
}

// TenantWizard handles the new tenant creation flow
type TenantWizard struct {
	cfg         TUIConfig
	inputs      []textinput.Model
	focusIndex  int
	err         error
	done        bool
	tenantID    int
	packageID   int
	packages    map[string]string
	packageList []string
	pkgCursor   int
	step        int // 0=inputs, 1=package selection, 2=creating, 3=done, 4=post-actions
	statusMsg   string
}

// NewTenantWizard creates a new tenant creation wizard
func NewTenantWizard(cfg TUIConfig) TenantWizard {
	inputs := make([]textinput.Model, 2)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Company Name"
	inputs[0].Focus()

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Number of Users"

	return TenantWizard{
		cfg:    cfg,
		inputs: inputs,
		step:   0,
	}
}

func (w TenantWizard) Init() tea.Cmd {
	return textinput.Blink
}

func (w TenantWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewMainMenu(w.cfg), nil
		case "tab", "down":
			if w.step == 0 {
				w.focusIndex++
				if w.focusIndex >= len(w.inputs) {
					w.focusIndex = 0
				}
				for i := range w.inputs {
					if i == w.focusIndex {
						w.inputs[i].Focus()
					} else {
						w.inputs[i].Blur()
					}
				}
			} else if w.step == 1 {
				if w.pkgCursor < len(w.packageList)-1 {
					w.pkgCursor++
				}
			}
		case "shift+tab", "up":
			if w.step == 0 {
				w.focusIndex--
				if w.focusIndex < 0 {
					w.focusIndex = len(w.inputs) - 1
				}
				for i := range w.inputs {
					if i == w.focusIndex {
						w.inputs[i].Focus()
					} else {
						w.inputs[i].Blur()
					}
				}
			} else if w.step == 1 {
				if w.pkgCursor > 0 {
					w.pkgCursor--
				}
			}
		case "enter":
			if w.step == 0 {
				// Validate inputs and move to package selection
				if w.inputs[0].Value() == "" || w.inputs[1].Value() == "" {
					w.err = fmt.Errorf("please fill in all fields")
					return w, nil
				}

				// Fetch packages
				packages, err := w.cfg.Client.ListPackages()
				if err != nil {
					w.err = err
					return w, nil
				}
				w.packages = packages
				w.packageList = make([]string, 0, len(packages)+1)
				for id, name := range packages {
					w.packageList = append(w.packageList, fmt.Sprintf("%s: %s", id, name))
				}
				w.packageList = append(w.packageList, "[Create New Package]")
				w.step = 1
				w.err = nil
			} else if w.step == 1 {
				// Create tenant
				w.step = 2
				return w, w.createTenant
			} else if w.step == 3 {
				return NewMainMenu(w.cfg), nil
			}
		}
	case tenantCreatedMsg:
		w.tenantID = int(msg)
		w.step = 3
		return w, nil
	case errMsg:
		w.err = error(msg)
		w.step = 0
		return w, nil
	}

	// Update text inputs
	if w.step == 0 {
		var cmd tea.Cmd
		w.inputs[w.focusIndex], cmd = w.inputs[w.focusIndex].Update(msg)
		return w, cmd
	}

	return w, nil
}

type tenantCreatedMsg int
type errMsg error

func (w TenantWizard) createTenant() tea.Msg {
	var userCount int
	fmt.Sscanf(w.inputs[1].Value(), "%d", &userCount)

	workflow := &workflows.NewTenantWorkflow{
		Client:             w.cfg.Client,
		TemplateTenantCode: "700",
		StartingCode:       701,
		TenantDefaults:     w.cfg.TenantDefaults,
		DefaultTemplateExt: w.cfg.DefaultTemplateExt,
		DefaultUA:          w.cfg.DefaultUA,
	}

	// Determine package ID
	var packageID int
	if w.pkgCursor == len(w.packageList)-1 {
		// Create new package
		packageID = 0
	} else {
		fmt.Sscanf(w.packageList[w.pkgCursor], "%d:", &packageID)
	}

	config := workflows.NewTenantConfig{
		CompanyName: w.inputs[0].Value(),
		UserCount:   userCount,
		PackageID:   packageID,
		ExtLength:   3,
		CountryID:   135,
	}

	tenantID, err := workflow.Execute(config)
	if err != nil {
		return errMsg(err)
	}

	return tenantCreatedMsg(tenantID)
}

func (w TenantWizard) View() string {
	s := titleStyle.Render("Create New Tenant") + "\n\n"

	switch w.step {
	case 0:
		s += "Company Name:\n"
		s += w.inputs[0].View() + "\n\n"
		s += "Number of Users:\n"
		s += w.inputs[1].View() + "\n\n"
		if w.err != nil {
			s += errorStyle.Render(w.err.Error()) + "\n\n"
		}
		s += helpStyle.Render("tab: next field • enter: continue • esc: back")
	case 1:
		s += "Select Package:\n\n"
		for i, pkg := range w.packageList {
			cursor := "  "
			style := blurredStyle
			if i == w.pkgCursor {
				cursor = "> "
				style = focusedStyle
			}
			s += cursor + style.Render(pkg) + "\n"
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: create tenant • esc: back")
	case 2:
		s += "Creating tenant...\n"
		if w.statusMsg != "" {
			s += helpStyle.Render(w.statusMsg) + "\n"
		}
	case 3:
		s += successStyle.Render(fmt.Sprintf("✓ Tenant created successfully! ID: %d", w.tenantID)) + "\n\n"
		s += "The following was copied from the template tenant:\n"
		s += "  • Tenant settings, codecs, UADs\n"
		s += "  • IVRs, Ring Groups, Extensions\n"
		s += "  • Trunk assignments, CLI routing\n\n"
		s += titleStyle.Render("Recommended Next Steps:") + "\n"
		s += "  1. Add licenses (Settings > About > License > Refresh)\n"
		s += "  2. Import users via CSV (Extension Management > Import CSV)\n"
		s += "  3. Enable SSO on all extensions\n"
		s += "  4. Upload greetings and program IVR\n"
		s += "  5. Set outbound Caller ID (Master Tenant > Sub-tenant settings)\n"
		s += "  6. Import DIDs\n\n"
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}

// DuplicateMenu handles object duplication
type DuplicateMenu struct {
	cfg     TUIConfig
	choices []string
	cursor  int
}

func NewDuplicateMenu(cfg TUIConfig) DuplicateMenu {
	return DuplicateMenu{
		cfg: cfg,
		choices: []string{
			"Duplicate IVR",
			"Duplicate Enhanced Ring Group",
			"Duplicate Voicemail Mailbox",
			"Back",
		},
	}
}

func (m DuplicateMenu) Init() tea.Cmd { return nil }

func (m DuplicateMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewMainMenu(m.cfg), nil
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter":
			switch m.cursor {
			case 0: // Duplicate IVR
				wizard := NewDuplicateWizard(m.cfg, "ivr")
				return wizard, wizard.Init()
			case 1: // Duplicate ERG
				wizard := NewDuplicateWizard(m.cfg, "erg")
				return wizard, wizard.Init()
			case 2: // Duplicate Voicemail
				wizard := NewDuplicateWizard(m.cfg, "voicemail")
				return wizard, wizard.Init()
			case 3: // Back
				return NewMainMenu(m.cfg), nil
			}
		}
	}
	return m, nil
}

func (m DuplicateMenu) View() string {
	s := titleStyle.Render("Duplicate Object") + "\n\n"
	for i, choice := range m.choices {
		cursor := "  "
		style := blurredStyle
		if m.cursor == i {
			cursor = "> "
			style = focusedStyle
		}
		s += cursor + style.Render(choice) + "\n"
	}
	s += "\n" + helpStyle.Render("↑/↓: navigate • enter: select • esc: back")
	return s
}

// CopySettingsMenu placeholder
type CopySettingsMenu struct {
	cfg TUIConfig
}

func NewCopySettingsMenu(cfg TUIConfig) CopySettingsMenu {
	return CopySettingsMenu{cfg: cfg}
}

func (m CopySettingsMenu) Init() tea.Cmd { return nil }

func (m CopySettingsMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "enter":
			return NewMainMenu(m.cfg), nil
		}
	}
	return m, nil
}

func (m CopySettingsMenu) View() string {
	s := titleStyle.Render("Copy Extension Settings") + "\n\n"
	s += "Coming soon...\n\n"
	s += helpStyle.Render("esc: back")
	return s
}
