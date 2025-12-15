package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"pbx-deploy/internal/client"
)

// DuplicateWizard handles object duplication within a tenant
type DuplicateWizard struct {
	client     *client.Client
	objectType string // "ivr", "erg", "voicemail"
	step       int    // 0=select tenant, 1=select object, 2=enter details, 3=duplicating, 4=done

	// Tenant selection
	tenants          map[string]client.Tenant
	tenantList       []string
	tenantIDs        []int
	tenantCursor     int
	selectedTenantID int

	// Object selection
	objects         []objectInfo
	objCursor       int
	selectedObjID   int
	selectedObjName string

	// New object details
	inputs     []textinput.Model
	focusIndex int

	// Result
	newID int
	err   error
}

type objectInfo struct {
	ID   int
	Name string
	Ext  string
}

// NewDuplicateWizard creates a wizard for duplicating objects
func NewDuplicateWizard(c *client.Client, objType string) DuplicateWizard {
	inputs := make([]textinput.Model, 2)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "New Extension Number"
	inputs[0].Focus()

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "New Name"

	return DuplicateWizard{
		client:     c,
		objectType: objType,
		step:       0,
		inputs:     inputs,
	}
}

func (w DuplicateWizard) Init() tea.Cmd {
	return w.loadTenants
}

type tenantsLoadedMsg struct {
	tenants map[string]client.Tenant
}

type objectsLoadedMsg struct {
	objects []objectInfo
}

type duplicatedMsg int

func (w DuplicateWizard) loadTenants() tea.Msg {
	tenants, err := w.client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	// Debug: should show tenant count
	w.client.Verbose = true // Force verbose during load
	return tenantsLoadedMsg{tenants: tenants}
}

func (w DuplicateWizard) loadObjects() tea.Msg {
	var objects []objectInfo

	switch w.objectType {
	case "ivr":
		ivrs, err := w.client.ListIVRs(w.selectedTenantID)
		if err != nil {
			return errMsg(err)
		}
		for idStr, ivr := range ivrs {
			id, _ := strconv.Atoi(idStr)
			objects = append(objects, objectInfo{ID: id, Name: ivr.Name, Ext: ivr.Ext})
		}
	case "erg":
		ergs, err := w.client.ListERGs(w.selectedTenantID)
		if err != nil {
			return errMsg(err)
		}
		for idStr, erg := range ergs {
			id, _ := strconv.Atoi(idStr)
			objects = append(objects, objectInfo{ID: id, Name: erg.Name, Ext: erg.Ext})
		}
	case "ring_group":
		rgs, err := w.client.ListRingGroups(w.selectedTenantID)
		if err != nil {
			return errMsg(err)
		}
		for idStr, rg := range rgs {
			id, _ := strconv.Atoi(idStr)
			objects = append(objects, objectInfo{ID: id, Name: rg.Name, Ext: rg.Ext})
		}
	}

	return objectsLoadedMsg{objects: objects}
}

func (w DuplicateWizard) duplicateObject() tea.Msg {
	newExt := w.inputs[0].Value()
	newName := w.inputs[1].Value()

	var newID int
	var err error

	switch w.objectType {
	case "ivr":
		newID, err = w.client.DuplicateIVR(w.selectedTenantID, w.selectedObjID, newExt, newName)
	case "erg":
		newID, err = w.client.CreateERG(w.selectedTenantID, newName, newExt, map[string]string{})
	}

	if err != nil {
		return errMsg(err)
	}

	return duplicatedMsg(newID)
}

func (w DuplicateWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	case objectsLoadedMsg:
		w.objects = msg.objects
		if len(w.objects) == 0 {
			w.err = fmt.Errorf("no %ss found in this tenant", w.objectType)
			w.step = 0
		} else {
			w.step = 1
		}
		return w, nil

	case duplicatedMsg:
		w.newID = int(msg)
		w.step = 4
		return w, nil

	case errMsg:
		w.err = error(msg)
		return w, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			if w.step == 0 {
				return NewDuplicateMenu(w.client), nil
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
			case 1:
				if w.objCursor > 0 {
					w.objCursor--
				}
			case 2:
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
			switch w.step {
			case 0:
				if w.tenantCursor < len(w.tenantList)-1 {
					w.tenantCursor++
				}
			case 1:
				if w.objCursor < len(w.objects)-1 {
					w.objCursor++
				}
			case 2:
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
					return w, w.loadObjects
				}
			case 1:
				w.selectedObjID = w.objects[w.objCursor].ID
				w.selectedObjName = w.objects[w.objCursor].Name
				// Pre-fill new name
				w.inputs[1].SetValue(w.selectedObjName + " (Copy)")
				w.step = 2
				return w, textinput.Blink
			case 2:
				if w.inputs[0].Value() == "" {
					w.err = fmt.Errorf("extension number is required")
					return w, nil
				}
				w.step = 3
				return w, w.duplicateObject
			case 4:
				return NewDuplicateMenu(w.client), nil
			}
		}
	}

	// Update text inputs
	if w.step == 2 {
		var cmd tea.Cmd
		w.inputs[w.focusIndex], cmd = w.inputs[w.focusIndex].Update(msg)
		return w, cmd
	}

	return w, nil
}

func (w DuplicateWizard) View() string {
	title := "Duplicate "
	switch w.objectType {
	case "ivr":
		title += "IVR"
	case "erg":
		title += "Enhanced Ring Group"
	case "ring_group":
		title += "Ring Group"
	case "voicemail":
		title += "Voicemail Mailbox"
	}

	s := titleStyle.Render(title) + "\n\n"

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
		s += fmt.Sprintf("Select %s to duplicate:\n\n", w.objectType)
		for i, obj := range w.objects {
			cursor := "  "
			style := blurredStyle
			if i == w.objCursor {
				cursor = "> "
				style = focusedStyle
			}
			s += cursor + style.Render(fmt.Sprintf("%s (ext: %s)", obj.Name, obj.Ext)) + "\n"
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: continue • esc: back")

	case 2:
		s += fmt.Sprintf("Duplicating: %s\n\n", w.selectedObjName)
		s += "New Extension Number:\n"
		s += w.inputs[0].View() + "\n\n"
		s += "New Name:\n"
		s += w.inputs[1].View() + "\n\n"
		s += helpStyle.Render("tab: next field • enter: duplicate • esc: back")

	case 3:
		s += "Duplicating...\n"

	case 4:
		s += successStyle.Render(fmt.Sprintf("✓ %s duplicated successfully! New ID: %d", w.objectType, w.newID)) + "\n\n"
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}
