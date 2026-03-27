package tui

import (
	"fmt"
	"strconv"

	"pbx-deploy/internal/client"

	tea "github.com/charmbracelet/bubbletea"
)

// TrunkListView shows trunk overview
type TrunkListView struct {
	cfg     TUIConfig
	trunks  map[string]client.Trunk
	list    []trunkItem
	cursor  int
	loading bool
	err     error
}

type trunkItem struct {
	ID   string
	Name string
	Host string
	Type string
}

func NewTrunkListView(cfg TUIConfig) TrunkListView {
	return TrunkListView{
		cfg:     cfg,
		loading: true,
	}
}

type trunksLoadedMsg struct {
	trunks map[string]client.Trunk
}

func (v TrunkListView) Init() tea.Cmd {
	return v.loadTrunks
}

func (v TrunkListView) loadTrunks() tea.Msg {
	trunks, err := v.cfg.Client.ListTrunks(0)
	if err != nil {
		return errMsg(err)
	}
	return trunksLoadedMsg{trunks}
}

func (v TrunkListView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case trunksLoadedMsg:
		v.trunks = msg.trunks
		v.list = make([]trunkItem, 0, len(v.trunks))
		for id, t := range v.trunks {
			v.list = append(v.list, trunkItem{
				ID:   id,
				Name: t.Name,
				Host: t.Host,
				Type: t.Type,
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
			return NewMainMenu(v.cfg), nil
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

func (v TrunkListView) View() string {
	s := titleStyle.Render("Trunk Management") + "\n\n"

	if v.loading {
		return s + "Loading trunks...\n"
	}
	if v.err != nil {
		return s + errorStyle.Render(v.err.Error()) + "\n\n" + helpStyle.Render("esc: back")
	}
	if len(v.list) == 0 {
		return s + "No trunks found.\n\n" + helpStyle.Render("esc: back")
	}

	s += fmt.Sprintf("  %-6s %-25s %-25s %s\n", "ID", "NAME", "HOST", "TYPE")
	s += "  " + "------" + " " + "-------------------------" + " " + "-------------------------" + " " + "------" + "\n"
	for i, t := range v.list {
		cursor := "  "
		if i == v.cursor {
			cursor = "> "
		}
		name := t.Name
		if len(name) > 25 {
			name = name[:22] + "..."
		}
		host := t.Host
		if len(host) > 25 {
			host = host[:22] + "..."
		}
		s += fmt.Sprintf("%s%-6s %-25s %-25s %s\n", cursor, t.ID, name, host, t.Type)
	}

	s += "\n" + helpStyle.Render("↑/↓: navigate • esc: back")
	return s
}

// LicenseRefreshView handles license refresh
type LicenseRefreshView struct {
	cfg       TUIConfig
	step      int // 0=loading, 1=done
	info      map[string]interface{}
	err       error
	refreshed bool
}

type licenseInfoMsg struct {
	info map[string]interface{}
}
type licenseRefreshedMsg struct{}

func NewLicenseRefreshView(cfg TUIConfig) LicenseRefreshView {
	return LicenseRefreshView{
		cfg: cfg,
	}
}

func (v LicenseRefreshView) Init() tea.Cmd {
	return v.refreshLicense
}

func (v LicenseRefreshView) refreshLicense() tea.Msg {
	if err := v.cfg.Client.RefreshLicense(); err != nil {
		return errMsg(err)
	}
	return licenseRefreshedMsg{}
}

func (v LicenseRefreshView) loadInfo() tea.Msg {
	info, err := v.cfg.Client.GetLicenseInfo()
	if err != nil {
		return errMsg(err)
	}
	return licenseInfoMsg{info}
}

func (v LicenseRefreshView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case licenseRefreshedMsg:
		v.refreshed = true
		return v, v.loadInfo
	case licenseInfoMsg:
		v.info = msg.info
		v.step = 1
		return v, nil
	case errMsg:
		v.err = error(msg)
		v.step = 1
		return v, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "enter":
			return NewMainMenu(v.cfg), nil
		}
	}
	return v, nil
}

func (v LicenseRefreshView) View() string {
	s := titleStyle.Render("License Management") + "\n\n"

	if v.step == 0 {
		if v.refreshed {
			s += "✓ License refreshed! Loading info...\n"
		} else {
			s += "Refreshing license...\n"
		}
		return s
	}

	if v.err != nil {
		return s + errorStyle.Render(v.err.Error()) + "\n\n" + helpStyle.Render("esc: back")
	}

	s += successStyle.Render("✓ License refreshed successfully") + "\n\n"
	if v.info != nil {
		for k, val := range v.info {
			s += fmt.Sprintf("  %s: %v\n", k, val)
		}
	}
	s += "\n" + helpStyle.Render("enter: back to menu")
	return s
}

// BulkSSOWizard enables SSO on all extensions in a tenant
type BulkSSOWizard struct {
	cfg      TUIConfig
	tenants  map[string]client.Tenant
	list     []tenantListItem
	cursor   int
	step     int // 0=select tenant, 1=enabling, 2=done
	loading  bool
	count    int
	err      error
	tenantID int
}

type ssoEnabledMsg int

func NewBulkSSOWizard(cfg TUIConfig) BulkSSOWizard {
	return BulkSSOWizard{
		cfg:     cfg,
		loading: true,
	}
}

func (w BulkSSOWizard) Init() tea.Cmd {
	return w.loadTenants
}

func (w BulkSSOWizard) loadTenants() tea.Msg {
	tenants, err := w.cfg.Client.ListTenants()
	if err != nil {
		return errMsg(err)
	}
	return tenantsLoadedMsg{tenants}
}

func (w BulkSSOWizard) enableSSO() tea.Msg {
	count, err := w.cfg.Client.BulkEnableSSO(w.tenantID)
	if err != nil {
		return errMsg(err)
	}
	return ssoEnabledMsg(count)
}

func (w BulkSSOWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tenantsLoadedMsg:
		w.tenants = msg.tenants
		w.list = make([]tenantListItem, 0, len(w.tenants))
		for idStr, t := range w.tenants {
			id, _ := strconv.Atoi(idStr)
			w.list = append(w.list, tenantListItem{
				ID:   id,
				Name: t.Name,
				Code: t.TenantCode,
			})
		}
		w.loading = false
		return w, nil
	case ssoEnabledMsg:
		w.count = int(msg)
		w.step = 2
		return w, nil
	case errMsg:
		w.err = error(msg)
		w.step = 2
		return w, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return NewMainMenu(w.cfg), nil
		case "up", "k":
			if w.cursor > 0 {
				w.cursor--
			}
		case "down", "j":
			if w.cursor < len(w.list)-1 {
				w.cursor++
			}
		case "enter":
			if w.step == 0 && len(w.list) > 0 {
				w.tenantID = w.list[w.cursor].ID
				w.step = 1
				return w, w.enableSSO
			} else if w.step == 2 {
				return NewMainMenu(w.cfg), nil
			}
		}
	}
	return w, nil
}

func (w BulkSSOWizard) View() string {
	s := titleStyle.Render("Bulk Enable SSO") + "\n\n"

	switch w.step {
	case 0:
		if w.loading {
			return s + "Loading tenants...\n"
		}
		s += "Select tenant to enable SSO on all extensions:\n\n"
		for i, t := range w.list {
			cursor := "  "
			if i == w.cursor {
				cursor = "> "
			}
			s += fmt.Sprintf("%s%s - %s (code: %s)\n", cursor, t.ID, t.Name, t.Code)
		}
		s += "\n" + helpStyle.Render("↑/↓: select • enter: enable SSO • esc: back")
	case 1:
		s += "Enabling SSO on all extensions...\n"
	case 2:
		if w.err != nil {
			s += errorStyle.Render(w.err.Error()) + "\n\n"
		} else {
			s += successStyle.Render(fmt.Sprintf("✓ SSO enabled on %d extensions", w.count)) + "\n\n"
		}
		s += helpStyle.Render("enter: back to menu")
	}

	return s
}

// DIDImportWizard handles DID CSV import
type DIDImportWizard struct {
	cfg  TUIConfig
	step int
}

func NewDIDImportWizard(cfg TUIConfig) DIDImportWizard {
	return DIDImportWizard{cfg: cfg}
}

func (w DIDImportWizard) Init() tea.Cmd { return nil }

func (w DIDImportWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "enter":
			return NewMainMenu(w.cfg), nil
		}
	}
	return w, nil
}

func (w DIDImportWizard) View() string {
	s := titleStyle.Render("Import DIDs") + "\n\n"
	s += "DID import is available via CLI:\n\n"
	s += "  " + focusedStyle.Render("pbx-deploy did import --tenant <id> --file dids.csv") + "\n\n"
	s += "The CSV format should have columns: did, tenant, destination\n\n"
	s += helpStyle.Render("esc: back")
	return s
}

// DashboardView shows system health
type DashboardView struct {
	cfg     TUIConfig
	data    map[string]interface{}
	loading bool
	err     error
}

type dashboardDataMsg struct {
	data map[string]interface{}
}

func NewDashboardView(cfg TUIConfig) DashboardView {
	return DashboardView{
		cfg:     cfg,
		loading: true,
	}
}

func (v DashboardView) Init() tea.Cmd {
	return v.loadDashboard
}

func (v DashboardView) loadDashboard() tea.Msg {
	data := make(map[string]interface{})

	if services, err := v.cfg.Client.GetServices(); err == nil {
		data["services"] = services
	}
	if ext, err := v.cfg.Client.GetExtOnline(); err == nil {
		data["ext_online"] = ext
	}
	if calls, err := v.cfg.Client.GetCallsOverview(); err == nil {
		data["calls"] = calls
	}
	if cpu, err := v.cfg.Client.GetCPU(); err == nil {
		data["cpu"] = cpu
	}
	if mem, err := v.cfg.Client.GetMemory(); err == nil {
		data["memory"] = mem
	}
	if disk, err := v.cfg.Client.GetDiskUsage(); err == nil {
		data["disk"] = disk
	}

	return dashboardDataMsg{data}
}

func (v DashboardView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dashboardDataMsg:
		v.data = msg.data
		v.loading = false
		return v, nil
	case errMsg:
		v.err = error(msg)
		v.loading = false
		return v, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			return NewMainMenu(v.cfg), nil
		case "r": // refresh
			v.loading = true
			return v, v.loadDashboard
		}
	}
	return v, nil
}

func (v DashboardView) View() string {
	s := titleStyle.Render("System Dashboard") + "\n\n"

	if v.loading {
		return s + "Loading system status...\n"
	}
	if v.err != nil {
		return s + errorStyle.Render(v.err.Error()) + "\n\n" + helpStyle.Render("esc: back")
	}

	for section, val := range v.data {
		s += focusedStyle.Render(section) + "\n"
		if m, ok := val.(map[string]interface{}); ok {
			for k, v := range m {
				s += fmt.Sprintf("  %s: %v\n", k, v)
			}
		} else {
			s += fmt.Sprintf("  %v\n", val)
		}
		s += "\n"
	}

	s += helpStyle.Render("r: refresh • esc: back")
	return s
}
