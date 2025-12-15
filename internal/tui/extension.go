package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"pbx-deploy/internal/client"
)

// ExtensionMenu shows extension management options
type ExtensionMenu struct {
	client  *client.Client
	choices []string
	cursor  int
}

func NewExtensionMenu(c *client.Client) ExtensionMenu {
	return ExtensionMenu{
		client: c,
		choices: []string{
			"Create Single Extension",
			"Create Extension Range",
			"Import Extensions from CSV",
			"Copy Extension Settings",
			"Back",
		},
	}
}

func (m ExtensionMenu) Init() tea.Cmd { return nil }

func (m ExtensionMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewMainMenu(m.client), nil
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
			case 0: // Create Single
				wizard := NewExtensionCreateWizard(m.client)
				return wizard, wizard.Init()
			case 1: // Create Range
				wizard := NewExtensionRangeWizard(m.client)
				return wizard, wizard.Init()
			case 2: // Import CSV
				// TODO: Implement CSV import wizard
				return m, nil
			case 3: // Copy Settings
				wizard := NewCopySettingsWizard(m.client)
				return wizard, wizard.Init()
			case 4: // Back
				return NewMainMenu(m.client), nil
			}
		}
	}
	return m, nil
}

func (m ExtensionMenu) View() string {
	s := titleStyle.Render("Extension Management") + "\n\n"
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

// ExtensionCreateWizard handles single extension creation
type ExtensionCreateWizard struct {
	client *client.Client
	step   int // 0=tenant, 1=details, 2=creating, 3=done

	// Tenant selection
	tenants          map[string]client.Tenant
	tenantList       []string
	tenantIDs        []int
	tenantCursor     int
	selectedTenantID int

	// Extension details
	inputs     []textinput.Model
	focusIndex int

	// Result
	createdID  int
	createdExt string
	err        error
}

func NewExtensionCreateWizard(c *client.Client) ExtensionCreateWizard {
	inputs := make([]textinput.Model, 4)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Extension Number (e.g., 200)"
	inputs[0].Focus()

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Name (e.g., John Doe)"

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Email (required)"

	inputs[3] = textinput.New()
	inputs[3].Placeholder = "Template Extension (default: 100)"
	inputs[3].SetValue("100")

	return ExtensionCreateWizard{
		client: c,
		step:   0,
		inputs: inputs,
	}
}

func (w ExtensionCreateWizard) Init() tea.Cmd {
	return w.loadTenants
}

func (w ExtensionCreateWizard) loadTenants() tea.Msg {
	tenants, err := w.client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	return tenantsLoadedMsg{tenants: tenants}
}

type extCreatedMsg struct {
	id  int
	ext string
}

func (w ExtensionCreateWizard) createExtension() tea.Msg {
	ext := w.inputs[0].Value()
	name := w.inputs[1].Value()
	email := w.inputs[2].Value()
	template := w.inputs[3].Value()

	id, err := w.client.CreateExtensionFromTemplate(w.selectedTenantID, template, ext, name, email)
	if err != nil {
		return errMsg(err)
	}

	return extCreatedMsg{id: id, ext: ext}
}

func (w ExtensionCreateWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tenantsLoadedMsg:
		w.tenants = msg.tenants
		w.tenantList = make([]string, 0, len(w.tenants))
		w.tenantIDs = make([]int, 0, len(w.tenants))
		for idStr, t := range w.tenants {
			id, _ := strconv.Atoi(idStr)
			w.tenantIDs = append(w.tenantIDs, id)
			w.tenantList = append(w.tenantList, fmt.Sprintf("%s (%s)", t.Name, t.TenantCode))
		}
		return w, nil

	case extCreatedMsg:
		w.createdID = msg.id
		w.createdExt = msg.ext
		w.step = 3
		return w, nil

	case errMsg:
		w.err = error(msg)
		return w, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewExtensionMenu(w.client), nil

		case "up", "k":
			if w.step == 0 && w.tenantCursor > 0 {
				w.tenantCursor--
			} else if w.step == 1 {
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
			}

		case "down", "j", "tab":
			if w.step == 0 && w.tenantCursor < len(w.tenantList)-1 {
				w.tenantCursor++
			} else if w.step == 1 {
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
			}

		case "enter":
			switch w.step {
			case 0:
				if len(w.tenantIDs) > 0 {
					w.selectedTenantID = w.tenantIDs[w.tenantCursor]
					w.step = 1
					return w, textinput.Blink
				}
			case 1:
				if w.inputs[0].Value() == "" || w.inputs[1].Value() == "" || w.inputs[2].Value() == "" {
					w.err = fmt.Errorf("extension, name, and email are required")
					return w, nil
				}
				w.step = 2
				return w, w.createExtension
			case 3:
				return NewExtensionMenu(w.client), nil
			}
		}
	}

	// Update text inputs
	if w.step == 1 {
		var cmd tea.Cmd
		w.inputs[w.focusIndex], cmd = w.inputs[w.focusIndex].Update(msg)
		return w, cmd
	}

	return w, nil
}

func (w ExtensionCreateWizard) View() string {
	s := titleStyle.Render("Create Extension") + "\n\n"

	if w.err != nil {
		s += errorStyle.Render("Error: "+w.err.Error()) + "\n\n"
	}

	switch w.step {
	case 0:
		s += "Select Tenant:\n\n"
		if len(w.tenantList) == 0 {
			s += blurredStyle.Render("Loading tenants...") + "\n"
		} else {
			for i, tenant := range w.tenantList {
				cursor := "  "
				style := blurredStyle
				if i == w.tenantCursor {
					cursor = "> "
					style = focusedStyle
				}
				s += cursor + style.Render(tenant) + "\n"
			}
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: continue • esc: back")

	case 1:
		s += "Extension Number:\n"
		s += w.inputs[0].View() + "\n\n"
		s += "Name:\n"
		s += w.inputs[1].View() + "\n\n"
		s += "Email:\n"
		s += w.inputs[2].View() + "\n\n"
		s += "Template Extension:\n"
		s += w.inputs[3].View() + "\n\n"
		s += helpStyle.Render("tab: next field • enter: create • esc: back")

	case 2:
		s += "Creating extension...\n"

	case 3:
		s += successStyle.Render(fmt.Sprintf("✓ Extension %s created (ID: %d)", w.createdExt, w.createdID)) + "\n\n"
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}

// ExtensionRangeWizard handles bulk extension creation
type ExtensionRangeWizard struct {
	client *client.Client
	step   int // 0=tenant, 1=range details, 2=creating, 3=done

	// Tenant selection
	tenants          map[string]client.Tenant
	tenantList       []string
	tenantIDs        []int
	tenantCursor     int
	selectedTenantID int

	// Range details
	inputs     []textinput.Model
	focusIndex int

	// Result
	createdCount int
	err          error
}

func NewExtensionRangeWizard(c *client.Client) ExtensionRangeWizard {
	inputs := make([]textinput.Model, 4)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Start Extension (e.g., 200)"
	inputs[0].Focus()

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "End Extension (e.g., 210)"

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Name Prefix (default: Extension)"
	inputs[2].SetValue("Extension")

	inputs[3] = textinput.New()
	inputs[3].Placeholder = "Template Extension (default: 100)"
	inputs[3].SetValue("100")

	return ExtensionRangeWizard{
		client: c,
		step:   0,
		inputs: inputs,
	}
}

func (w ExtensionRangeWizard) Init() tea.Cmd {
	return w.loadTenants
}

func (w ExtensionRangeWizard) loadTenants() tea.Msg {
	tenants, err := w.client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	return tenantsLoadedMsg{tenants: tenants}
}

type rangeCreatedMsg struct {
	count int
}

func (w ExtensionRangeWizard) createRange() tea.Msg {
	startExt, _ := strconv.Atoi(w.inputs[0].Value())
	endExt, _ := strconv.Atoi(w.inputs[1].Value())
	prefix := w.inputs[2].Value()
	template := w.inputs[3].Value()

	ids, err := w.client.CreateExtensionRange(w.selectedTenantID, template, startExt, endExt, prefix)
	if err != nil {
		return errMsg(err)
	}

	return rangeCreatedMsg{count: len(ids)}
}

func (w ExtensionRangeWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tenantsLoadedMsg:
		w.tenants = msg.tenants
		w.tenantList = make([]string, 0, len(w.tenants))
		w.tenantIDs = make([]int, 0, len(w.tenants))
		for idStr, t := range w.tenants {
			id, _ := strconv.Atoi(idStr)
			w.tenantIDs = append(w.tenantIDs, id)
			w.tenantList = append(w.tenantList, fmt.Sprintf("%s (%s)", t.Name, t.TenantCode))
		}
		return w, nil

	case rangeCreatedMsg:
		w.createdCount = msg.count
		w.step = 3
		return w, nil

	case errMsg:
		w.err = error(msg)
		return w, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewExtensionMenu(w.client), nil

		case "up", "k":
			if w.step == 0 && w.tenantCursor > 0 {
				w.tenantCursor--
			} else if w.step == 1 {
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
			}

		case "down", "j", "tab":
			if w.step == 0 && w.tenantCursor < len(w.tenantList)-1 {
				w.tenantCursor++
			} else if w.step == 1 {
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
			}

		case "enter":
			switch w.step {
			case 0:
				if len(w.tenantIDs) > 0 {
					w.selectedTenantID = w.tenantIDs[w.tenantCursor]
					w.step = 1
					return w, textinput.Blink
				}
			case 1:
				if w.inputs[0].Value() == "" || w.inputs[1].Value() == "" {
					w.err = fmt.Errorf("start and end extension are required")
					return w, nil
				}
				start, _ := strconv.Atoi(w.inputs[0].Value())
				end, _ := strconv.Atoi(w.inputs[1].Value())
				if start > end {
					w.err = fmt.Errorf("start must be <= end")
					return w, nil
				}
				w.step = 2
				return w, w.createRange
			case 3:
				return NewExtensionMenu(w.client), nil
			}
		}
	}

	// Update text inputs
	if w.step == 1 {
		var cmd tea.Cmd
		w.inputs[w.focusIndex], cmd = w.inputs[w.focusIndex].Update(msg)
		return w, cmd
	}

	return w, nil
}

func (w ExtensionRangeWizard) View() string {
	s := titleStyle.Render("Create Extension Range") + "\n\n"

	if w.err != nil {
		s += errorStyle.Render("Error: "+w.err.Error()) + "\n\n"
	}

	switch w.step {
	case 0:
		s += "Select Tenant:\n\n"
		if len(w.tenantList) == 0 {
			s += blurredStyle.Render("Loading tenants...") + "\n"
		} else {
			for i, tenant := range w.tenantList {
				cursor := "  "
				style := blurredStyle
				if i == w.tenantCursor {
					cursor = "> "
					style = focusedStyle
				}
				s += cursor + style.Render(tenant) + "\n"
			}
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: continue • esc: back")

	case 1:
		s += "Start Extension:\n"
		s += w.inputs[0].View() + "\n\n"
		s += "End Extension:\n"
		s += w.inputs[1].View() + "\n\n"
		s += "Name Prefix:\n"
		s += w.inputs[2].View() + "\n\n"
		s += "Template Extension:\n"
		s += w.inputs[3].View() + "\n\n"
		s += helpStyle.Render("tab: next field • enter: create • esc: back")

	case 2:
		s += "Creating extensions...\n"
		s += blurredStyle.Render("This may take a moment...") + "\n"

	case 3:
		s += successStyle.Render(fmt.Sprintf("✓ Created %d extensions", w.createdCount)) + "\n\n"
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}
