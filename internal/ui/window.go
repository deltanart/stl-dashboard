package ui

import (
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

type Window struct {
	Win          *adw.ApplicationWindow
	toastOverlay *adw.ToastOverlay
	splitView    *adw.NavigationSplitView
	sidebar      *Sidebar

	searchBar    *gtk.SearchBar
	searchEntry  *gtk.SearchEntry
	searchToggle *gtk.ToggleButton
	spinner      *gtk.Spinner
	stack        *gtk.Stack
	contentPage  *adw.NavigationPage

	state *AppState

	onSearchChanged func(query string)

	// Injected by wiring code after construction
	showDashboard func(artistID int64)
	showProject   func(projectID int64)
	onRescan      func()
	onSettings    func()
}

func NewWindow(app *adw.Application, state *AppState) *Window {
	w := &Window{state: state}

	w.Win = adw.NewApplicationWindow(&app.Application)
	w.Win.SetTitle("STL Dashboard")
	w.Win.SetDefaultSize(1200, 800)

	w.toastOverlay = adw.NewToastOverlay()
	w.Win.SetContent(w.toastOverlay)

	w.splitView = adw.NewNavigationSplitView()
	w.splitView.SetSidebarWidthFraction(0.25)
	w.toastOverlay.SetChild(w.splitView)

	// Sidebar
	w.sidebar = NewSidebar(func(artistID int64) {
		if w.showDashboard != nil {
			w.showDashboard(artistID)
		}
	})
	sidebarPage := adw.NewNavigationPage(w.sidebar.Box, "Artists")
	w.splitView.SetSidebar(sidebarPage)

	// Content: ToolbarView containing HeaderBar + SearchBar + Stack
	w.stack = gtk.NewStack()
	w.stack.SetTransitionType(gtk.StackTransitionTypeCrossfade)

	w.searchEntry = gtk.NewSearchEntry()
	w.searchEntry.ConnectSearchChanged(func() {
		if w.onSearchChanged != nil {
			w.onSearchChanged(w.searchEntry.Text())
		}
	})

	w.searchBar = gtk.NewSearchBar()
	w.searchBar.SetChild(w.searchEntry)
	w.searchBar.ConnectEntry(w.searchEntry)

	header := adw.NewHeaderBar()

	w.spinner = gtk.NewSpinner()
	w.spinner.SetVisible(false)
	header.PackStart(w.spinner)

	w.searchToggle = gtk.NewToggleButton()
	w.searchToggle.SetIconName("system-search-symbolic")
	w.searchToggle.ConnectToggled(func() {
		w.searchBar.SetSearchMode(w.searchToggle.Active())
	})
	header.PackEnd(w.searchToggle)

	menuBtn := gtk.NewMenuButton()
	menuBtn.SetIconName("open-menu-symbolic")
	menuBtn.SetMenuModel(w.buildMenu())
	header.PackEnd(menuBtn)

	toolbarView := adw.NewToolbarView()
	toolbarView.AddTopBar(header)
	toolbarView.AddTopBar(w.searchBar)
	toolbarView.SetContent(w.stack)

	w.contentPage = adw.NewNavigationPage(toolbarView, "Content")
	w.splitView.SetContent(w.contentPage)

	w.wireActions(app)

	return w
}

func (w *Window) buildMenu() *gio.Menu {
	menu := gio.NewMenu()
	menu.Append("Rescan", "win.rescan")
	menu.Append("Settings", "win.settings")
	menu.Append("Quit", "app.quit")
	return menu
}

func (w *Window) SetScanInProgress(active bool) {
	w.spinner.SetVisible(active)
	if active {
		w.spinner.Start()
	} else {
		w.spinner.Stop()
	}
}

func (w *Window) wireActions(app *adw.Application) {
	rescanAct := gio.NewSimpleAction("rescan", nil)
	rescanAct.ConnectActivate(func(_ *glib.Variant) {
		if w.onRescan != nil {
			w.onRescan()
		}
	})
	w.Win.ActionMap.AddAction(rescanAct)

	settingsAct := gio.NewSimpleAction("settings", nil)
	settingsAct.ConnectActivate(func(_ *glib.Variant) {
		if w.onSettings != nil {
			w.onSettings()
		}
	})
	w.Win.ActionMap.AddAction(settingsAct)

	toggleSearchAct := gio.NewSimpleAction("toggle-search", nil)
	toggleSearchAct.ConnectActivate(func(_ *glib.Variant) {
		w.searchToggle.SetActive(!w.searchToggle.Active())
	})
	w.Win.ActionMap.AddAction(toggleSearchAct)
	app.SetAccelsForAction("win.toggle-search", []string{"<Control>f"})
}

func (w *Window) ShowToast(message string) {
	toast := adw.NewToast(message)
	toast.SetTimeout(3)
	w.toastOverlay.AddToast(toast)
}

func (w *Window) ShowToastWithAction(message, label string, action func()) {
	toast := adw.NewToast(message)
	toast.SetTimeout(5)
	toast.SetButtonLabel(label)
	toast.ConnectButtonClicked(func() { action() })
	w.toastOverlay.AddToast(toast)
}

func (w *Window) SetShowDashboard(fn func(int64))  { w.showDashboard = fn }
func (w *Window) SetShowProject(fn func(int64))    { w.showProject = fn }
func (w *Window) SetOnRescan(fn func())            { w.onRescan = fn }
func (w *Window) SetOnSettings(fn func())          { w.onSettings = fn }
func (w *Window) SetSearchChangedHandler(fn func(string)) { w.onSearchChanged = fn }

func (w *Window) Sidebar() *Sidebar               { return w.sidebar }
func (w *Window) Stack() *gtk.Stack               { return w.stack }
func (w *Window) SplitView() *adw.NavigationSplitView { return w.splitView }
