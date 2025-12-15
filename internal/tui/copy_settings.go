package tui

import (
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"pbx-deploy/internal/client"
)

// CopySettingsWizard handles copying settings between extensions
type CopySettingsWizard struct {
	client *client.Client
	step   int // 0=tenant, 1=source ext, 2=target exts, 3=settings, 4=copying, 5=done

	// Tenant selection
	tenants          map[string]client.Tenant
	tenantList       []string
	tenantIDs        []int
	tenantCursor     int
	selectedTenantID int

	// Extension selection
	extensions    map[string]client.Extension
	extList       []extInfo
	extCursor     int
	sourceExtID   int
	sourceExtName string

	// Target extensions (multi-select)
	targetSelected []bool

	// Settings selection
	settings         []string
	settingNames     []string
	settingsSelected []bool
	settingsCursor   int

	err error
}

type extInfo struct {
	ID   int
	Ext  string
	Name string
}

// NewCopySettingsWizard creates a new copy settings wizard
func NewCopySettingsWizard(c *client.Client) CopySettingsWizard {
	return CopySettingsWizard{
		client:   c,
		step:     0,
		settings: []string{"voicemail", "forwarding", "recording"},
		settingNames: []string{
			"Voicemail Settings",
			"Call Forwarding",
			"Call Recording",
		},
	}
}

func (w CopySettingsWizard) Init() tea.Cmd {
	return w.loadTenants
}

type extLoadedMsg struct {
	extensions map[string]client.Extension
}

type copyDoneMsg struct{}

func (w CopySettingsWizard) loadTenants() tea.Msg {
	tenants, err := w.client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	return tenantsLoadedMsg{tenants: tenants}
}

func (w CopySettingsWizard) loadExtensions() tea.Msg {
	exts, err := w.client.ListExtensions(w.selectedTenantID)
	if err != nil {
		return errMsg(err)
	}
	return extLoadedMsg{extensions: exts}
}

func (w CopySettingsWizard) copySettings() tea.Msg {
	// Collect selected target IDs
	var targetIDs []int
	for i, selected := range w.targetSelected {
		if selected && w.extList[i].ID != w.sourceExtID {
			targetIDs = append(targetIDs, w.extList[i].ID)
		}
	}

	// Collect selected settings
	var selectedSettings []string
	for i, selected := range w.settingsSelected {
		if selected {
			selectedSettings = append(selectedSettings, w.settings[i])
		}
	}

	err := w.client.CopyExtensionSettings(w.selectedTenantID, w.sourceExtID, targetIDs, selectedSettings)
	if err != nil {
		return errMsg(err)
	}

	return copyDoneMsg{}
}

func (w CopySettingsWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	case extLoadedMsg:
		w.extensions = msg.extensions
		w.extList = make([]extInfo, 0, len(w.extensions))
		for idStr, ext := range w.extensions {
			id, _ := strconv.Atoi(idStr)
			w.extList = append(w.extList, extInfo{ID: id, Ext: ext.Ext, Name: ext.Name})
		}
		if len(w.extList) == 0 {
			w.err = fmt.Errorf("no extensions found in this tenant")
			w.step = 0
		} else {
			w.targetSelected = make([]bool, len(w.extList))
			w.settingsSelected = make([]bool, len(w.settings))
			// Default all settings to selected
			for i := range w.settingsSelected {
				w.settingsSelected[i] = true
			}
			w.step = 1
		}
		return w, nil

	case copyDoneMsg:
		w.step = 5
		return w, nil

	case errMsg:
		w.err = error(msg)
		return w, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			if w.step == 0 {
				return NewMainMenu(w.client), nil
			}
			w.step--
			w.err = nil
			return w, nil

		case "up", "k":
			switch w.step {
			case 0:
				if w.tenantCursor > 0 {
					w.tenantCursor--
				}
			case 1, 2:
				if w.extCursor > 0 {
					w.extCursor--
				}
			case 3:
				if w.settingsCursor > 0 {
					w.settingsCursor--
				}
			}

		case "down", "j":
			switch w.step {
			case 0:
				if w.tenantCursor < len(w.tenantList)-1 {
					w.tenantCursor++
				}
			case 1, 2:
				if w.extCursor < len(w.extList)-1 {
					w.extCursor++
				}
			case 3:
				if w.settingsCursor < len(w.settings)-1 {
					w.settingsCursor++
				}
			}

		case " ": // Space to toggle selection
			switch w.step {
			case 2:
				w.targetSelected[w.extCursor] = !w.targetSelected[w.extCursor]
			case 3:
				w.settingsSelected[w.settingsCursor] = !w.settingsSelected[w.settingsCursor]
			}

		case "a": // Select all
			if w.step == 2 {
				for i := range w.targetSelected {
					if w.extList[i].ID != w.sourceExtID {
						w.targetSelected[i] = true
					}
				}
			}

		case "n": // Select none
			if w.step == 2 {
				for i := range w.targetSelected {
					w.targetSelected[i] = false
				}
			}

		case "enter":
			switch w.step {
			case 0:
				if len(w.tenantIDs) > 0 {
					w.selectedTenantID = w.tenantIDs[w.tenantCursor]
					return w, w.loadExtensions
				}
			case 1:
				w.sourceExtID = w.extList[w.extCursor].ID
				w.sourceExtName = fmt.Sprintf("%s (%s)", w.extList[w.extCursor].Name, w.extList[w.extCursor].Ext)
				w.extCursor = 0
				w.step = 2
			case 2:
				// Check at least one target selected
				anySelected := false
				for i, sel := range w.targetSelected {
					if sel && w.extList[i].ID != w.sourceExtID {
						anySelected = true
						break
					}
				}
				if !anySelected {
					w.err = fmt.Errorf("please select at least one target extension")
					return w, nil
				}
				w.step = 3
			case 3:
				// Check at least one setting selected
				anySelected := false
				for _, sel := range w.settingsSelected {
					if sel {
						anySelected = true
						break
					}
				}
				if !anySelected {
					w.err = fmt.Errorf("please select at least one setting")
					return w, nil
				}
				w.step = 4
				return w, w.copySettings
			case 5:
				return NewMainMenu(w.client), nil
			}
		}
	}

	return w, nil
}

func (w CopySettingsWizard) View() string {
	s := titleStyle.Render("Copy Extension Settings") + "\n\n"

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
		s += "Select Source Extension:\n\n"
		for i, ext := range w.extList {
			cursor := "  "
			style := blurredStyle
			if i == w.extCursor {
				cursor = "> "
				style = focusedStyle
			}
			s += cursor + style.Render(fmt.Sprintf("%s (%s)", ext.Name, ext.Ext)) + "\n"
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: continue • esc: back")

	case 2:
		s += fmt.Sprintf("Copy from: %s\n\n", w.sourceExtName)
		s += "Select Target Extensions:\n\n"
		for i, ext := range w.extList {
			if ext.ID == w.sourceExtID {
				continue
			}
			cursor := "  "
			style := blurredStyle
			if i == w.extCursor {
				cursor = "> "
				style = focusedStyle
			}
			checkbox := "[ ]"
			if w.targetSelected[i] {
				checkbox = "[✓]"
			}
			s += cursor + style.Render(fmt.Sprintf("%s %s (%s)", checkbox, ext.Name, ext.Ext)) + "\n"
		}
		s += "\n" + helpStyle.Render("↑/↓: navigate • space: toggle • a: all • n: none • enter: continue")

	case 3:
		s += "Select Settings to Copy:\n\n"
		for i, name := range w.settingNames {
			cursor := "  "
			style := blurredStyle
			if i == w.settingsCursor {
				cursor = "> "
				style = focusedStyle
			}
			checkbox := "[ ]"
			if w.settingsSelected[i] {
				checkbox = "[✓]"
			}
			s += cursor + style.Render(fmt.Sprintf("%s %s", checkbox, name)) + "\n"
		}
		s += "\n" + helpStyle.Render("↑/↓: navigate • space: toggle • enter: copy • esc: back")

	case 4:
		s += "Copying settings...\n"

	case 5:
		count := 0
		for i, sel := range w.targetSelected {
			if sel && w.extList[i].ID != w.sourceExtID {
				count++
			}
		}
		s += successStyle.Render(fmt.Sprintf("✓ Settings copied to %d extensions!", count)) + "\n\n"
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}
