package ui

import (
	"context"
	"log"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/user/stl-dashboard/internal/config"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/scanner"
	"github.com/user/stl-dashboard/internal/thumbs"
	"github.com/user/stl-dashboard/internal/ui/dashboard"
	"github.com/user/stl-dashboard/internal/ui/project"
	"github.com/user/stl-dashboard/internal/ui/settings"
)

const AppID = "com.example.stldashboard"

func NewApplication() *adw.Application {
	app := adw.NewApplication(AppID, 0)
	app.ConnectActivate(func() {
		ctx, cancel := context.WithCancel(context.Background())

		database, err := db.Open(config.DataDir())
		if err != nil {
			log.Fatalf("open db: %v", err)
		}

		cfg, err := config.Load(database)
		if err != nil {
			log.Fatalf("load config: %v", err)
		}

		thumbSvc := thumbs.NewService(cfg.ThumbnailCacheDir, database)
		thumbSvc.Start(ctx)

		state := &AppState{
			DB:     database,
			Thumbs: thumbSvc,
			Config: cfg,
		}

		win := NewWindow(app, state)

		// projView is assigned below; capture by closure so the dashboard callback
		// sees the final pointer value (set before any user interaction can fire it).
		var projView *project.View

		dashView := dashboard.NewView(database.Projects, thumbSvc, func(projectID int64) {
			if err := projView.Load(ctx, projectID); err != nil {
				win.ShowToast("Failed to load project")
				return
			}
			win.Stack().SetVisibleChildName("project")
		})
		win.Stack().AddNamed(dashView.Widget, "dashboard")
		win.Stack().SetVisibleChildName("dashboard")

		projView = project.NewView(database, func() {
			win.Stack().SetVisibleChildName("dashboard")
		}, func(projectID int64) {
			_ = dashView.Load(ctx)
		})
		projView.SetOnEditRequested(func(projectID int64) {
			proj, err := database.Projects.GetByID(ctx, projectID)
			if err != nil {
				win.ShowToast("Failed to load project")
				return
			}
			project.ShowEditDialog(&win.Win.Window, database, proj, func() {
				if cfg.BaseDirectory != "" {
					s := scanner.NewScanner(database, cfg.BaseDirectory)
					go func() {
						_ = s.ScanProject(ctx, projectID)
						glib.IdleAdd(func() {
							_ = projView.Load(ctx, projectID)
							_ = dashView.Load(ctx)
						})
					}()
				} else {
					_ = projView.Load(ctx, projectID)
					_ = dashView.Load(ctx)
				}
			})
		})
		win.Stack().AddNamed(projView.Widget, "project")

		win.SetShowDashboard(func(artistID int64) {
			dashView.SetArtistFilter(artistID)
			win.Stack().SetVisibleChildName("dashboard")
		})

		win.SetShowProject(func(projectID int64) {
			if err := projView.Load(ctx, projectID); err != nil {
				win.ShowToast("Failed to load project")
				return
			}
			win.Stack().SetVisibleChildName("project")
		})

		win.SetSearchChangedHandler(func(query string) {
			dashView.SetSearchFilter(query)
		})

		win.SetOnRescan(func() {
			if cfg.BaseDirectory == "" {
				win.ShowToastWithAction("No base directory configured", "Settings", func() {
					settings.ShowDialog(&win.Win.Window, cfg, database, func(newCfg *config.Config) {
						cfg = newCfg
						state.Config = newCfg
					})
				})
				return
			}
			s := scanner.NewScanner(database, cfg.BaseDirectory)
			win.SetScanInProgress(true)
			go func() {
				errs := s.Scan(ctx, nil)
				glib.IdleAdd(func() {
					win.SetScanInProgress(false)
					reloadData(ctx, database, win, dashView)
					if len(errs) > 0 {
						for _, e := range errs {
							log.Printf("scan error: %v", e)
						}
						win.ShowToast("Scan completed with errors")
					} else {
						win.ShowToast("Scan complete")
					}
				})
			}()
		})

		win.SetOnSettings(func() {
			settings.ShowDialog(&win.Win.Window, cfg, database, func(newCfg *config.Config) {
				cfg = newCfg
				state.Config = newCfg
			})
		})

		// File watcher for live updates
		if cfg.BaseDirectory != "" {
			s := scanner.NewScanner(database, cfg.BaseDirectory)
			state.Scanner = s
			w := scanner.NewWatcher(s, database, cfg.BaseDirectory)
			if err := w.Start(ctx, func(projectID int64) {
				glib.IdleAdd(func() {
					_ = dashView.Load(ctx)
				})
			}); err != nil {
				log.Printf("watcher start: %v", err)
			}
		}

		// Initial data load
		reloadData(ctx, database, win, dashView)

		if cfg.ScanOnStartup && cfg.BaseDirectory != "" {
			s := scanner.NewScanner(database, cfg.BaseDirectory)
			go func() {
				s.Scan(ctx, nil)
				glib.IdleAdd(func() {
					reloadData(ctx, database, win, dashView)
				})
			}()
		}

		win.Win.ConnectCloseRequest(func() bool {
			cancel()
			database.Close()
			return false
		})

		win.Win.Present()
	})
	return app
}

func reloadData(ctx context.Context, database *db.Database, win *Window, dashView *dashboard.View) {
	artists, _ := database.Artists.GetAll(ctx)
	win.Sidebar().Populate(artists)
	_ = dashView.Load(ctx)
}
