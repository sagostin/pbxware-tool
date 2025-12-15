package tui

import (
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"pbx-deploy/internal/client"
)

// TenantListView shows all tenants
type TenantListView struct {
	client  *client.Client
	tenants map[string]client.Tenant
	list    []tenantListItem
	cursor  int
	loading bool
	err     error
}

type tenantListItem struct {
	ID   int
	Name string
	Code string
	Pkg  string
}

func NewTenantListView(c *client.Client) TenantListView {
	return TenantListView{
		client:  c,
		loading: true,
	}
}

func (v TenantListView) Init() tea.Cmd {
	return v.loadTenants
}

func (v TenantListView) loadTenants() tea.Msg {
	tenants, err := v.client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	return tenantsLoadedMsg{tenants: tenants}
}

func (v TenantListView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tenantsLoadedMsg:
		v.tenants = msg.tenants
		v.list = make([]tenantListItem, 0, len(v.tenants))
		for idStr, t := range v.tenants {
			id, _ := strconv.Atoi(idStr)
			v.list = append(v.list, tenantListItem{
				ID:   id,
				Name: t.Name,
				Code: t.TenantCode,
				Pkg:  t.Package,
			})
		}
		v.loading = false
		return v, nil

	case errMsg:
		v.err = error(msg)
		v.loading = false
		return v, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			return NewMainMenu(v.client), nil
		case "up", "k":
			if v.cursor > 0 {
				v.cursor--
			}
		case "down", "j":
			if v.cursor < len(v.list)-1 {
				v.cursor++
			}
		}
	}

	return v, nil
}

func (v TenantListView) View() string {
	s := titleStyle.Render("Tenants") + "\n\n"

	if v.err != nil {
		s += errorStyle.Render("Error: "+v.err.Error()) + "\n\n"
		s += helpStyle.Render("esc: back")
		return s
	}

	if v.loading {
		s += blurredStyle.Render("Loading tenants...") + "\n"
		return s
	}

	if len(v.list) == 0 {
		s += blurredStyle.Render("No tenants found.") + "\n\n"
		s += helpStyle.Render("esc: back")
		return s
	}

	// Header
	s += fmt.Sprintf("  %-4s  %-6s  %-30s  %s\n", "ID", "CODE", "NAME", "PACKAGE")
	s += "  " + blurredStyle.Render("----  ------  ------------------------------  -------") + "\n"

	for i, t := range v.list {
		cursor := "  "
		style := blurredStyle
		if i == v.cursor {
			cursor = "> "
			style = focusedStyle
		}
		line := fmt.Sprintf("%-4d  %-6s  %-30s  %s", t.ID, t.Code, t.Name, t.Pkg)
		s += cursor + style.Render(line) + "\n"
	}

	s += "\n" + helpStyle.Render("↑/↓: navigate • esc: back")
	return s
}
