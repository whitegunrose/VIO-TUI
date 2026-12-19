package main

import (
	"VIO/internal/canvas"
	"VIO/internal/store"
	"VIO/internal/theme"
	"VIO/internal/views/settings"
	"VIO/internal/widgets"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rivo/tview"
)

func main() {
	// Must run before any widget is built
	theme.ApplyTheme()

	// Load local JSON data (offers to restore data.json.bak if it's unreadable)
	data := loadOrRecover()

	// An unreadable config.json (bad JSON, or a token saved under another
	// user or host name) isn't fatal: start without Canvas, keep the domain
	// and poll minutes, and ask the user to enter the token again. The file
	// is only rewritten when they save new settings.
	canvasCfg, cfgExists, err := store.LoadCanvasConfig()
	var unreadable *store.UnreadableConfigError
	needsReconnect := errors.As(err, &unreadable)
	if err != nil && !needsReconnect {
		panic(err)
	}
	if canvasCfg.PollMinutes <= 0 {
		canvasCfg.PollMinutes = 5
	}

	// Create new TUI Application
	app := tview.NewApplication()

	// Pages: Home and the sections in the nav bar (US-41)
	router := widgets.NewRouter(app, data)
	app.SetInputCapture(router.Capture)
	syncStatus := router.Status()
	syncStatus.SetConfigured(canvasCfg.HasCredentials())
	if needsReconnect {
		syncStatus.NeedsReconnect()
	}

	// Keep "synced 3m ago", the Today strip and the Now list current while VIO stays open
	go func() {
		for range time.Tick(30 * time.Second) {
			app.QueueUpdateDraw(func() {
				syncStatus.Refresh()
				router.Refresh()
			})
		}
	}()

	var mu sync.Mutex
	lastSyncStatus := "Canvas sync is optional. Press [white::b]c[::-] on Home to configure it."
	if needsReconnect {
		if unreadable.TokenOnly {
			lastSyncStatus = "[yellow]Your saved Canvas API key can't be read on this computer[-] (the user or host name may have changed).\nEnter your API key again and press Save to reconnect."
		} else {
			lastSyncStatus = "[yellow]Your Canvas settings file can't be read.[-]\nEnter your Canvas domain and API key again and press Save to reconnect."
		}
	}
	var stopPolling chan struct{}

	refreshHome := router.Refresh

	syncNow := func() {
		cfg := canvasCfg
		if !cfg.HasCredentials() {
			return
		}

		// QueueUpdateDraw blocks until the event loop runs the update, so it
		// must only be called from this goroutine: syncNow itself runs before
		// app.Run() at startup and on the UI thread when settings are saved.
		go func() {
			app.QueueUpdateDraw(syncStatus.Started)

			mu.Lock()
			snapshot := *data
			mu.Unlock()
			updated, err := canvas.SyncCoursesAndAssignments(cfg, snapshot)
			app.QueueUpdateDraw(func() {
				mu.Lock()
				defer mu.Unlock()

				syncStatus.Finished(err, time.Now())
				if err != nil {
					if widgets.IsOffline(err) {
						lastSyncStatus = fmt.Sprintf("[yellow]Canvas is unreachable (offline?):[-] %v", err)
					} else {
						lastSyncStatus = fmt.Sprintf("[red]Canvas sync failed:[-] %v", err)
					}
					return
				}

				// Sync only touches courses and assignments; keep tasks, notes and
				// manual assignments edited since it started
				updated.Tasks = data.Tasks
				updated.Notes = data.Notes
				updated.Courses = canvas.MergeCourses(data.Courses, updated.Courses)
				updated.Assignments = canvas.KeepManual(updated.Assignments, data.Assignments)
				// The user's own assignment fields survive the sync; ones for
				// assignments gone from Canvas are kept 30 days (US-22)
				updated.AssignmentMeta = canvas.ReconcileMeta(data.AssignmentMeta, updated.Assignments, time.Now())
				*data = updated

				if err := store.SaveAppData(*data); err != nil {
					lastSyncStatus = fmt.Sprintf("[yellow]Canvas synced, but saving cache failed:[-] %v", err)
					refreshHome()
					return
				}

				refreshHome()
				lastSyncStatus = fmt.Sprintf("[green]Canvas synced[-] %s", time.Now().Format("3:04 PM"))
			})
		}()
	}

	startPolling := func() {
		if stopPolling != nil {
			close(stopPolling)
		}

		syncStatus.SetConfigured(canvasCfg.HasCredentials())
		if !canvasCfg.HasCredentials() {
			stopPolling = nil
			return
		}

		stopPolling = make(chan struct{})
		syncNow()

		ticker := time.NewTicker(canvasCfg.PollInterval())
		go func(stop <-chan struct{}) {
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					syncNow()
				case <-stop:
					return
				}
			}
		}(stopPolling)
	}

	showHome := func() {
		router.Show(widgets.SectionHome)
	}

	var openCanvasSettings func()
	openCanvasSettings = func() {
		page := settings.CanvasSettingsPage(
			app,
			canvasCfg,
			lastSyncStatus,
			func(newCfg store.CanvasConfig) {
				if err := store.SaveCanvasConfig(newCfg); err != nil {
					lastSyncStatus = fmt.Sprintf("[red]Failed to save Canvas config:[-] %v", err)
					openCanvasSettings()
					return
				}

				mu.Lock()
				canvasCfg = newCfg
				if canvasCfg.PollMinutes <= 0 {
					canvasCfg.PollMinutes = 5
				}
				lastSyncStatus = "[green]Canvas settings saved.[-]"
				mu.Unlock()

				startPolling()
				showHome()
			},
			func() {
				showHome()
			},
		)

		app.SetRoot(page, true).SetFocus(page)
	}

	router.SetCanvasSettings(openCanvasSettings)

	if !cfgExists {
		modal := tview.NewModal().
			SetText("Configure Canvas now?\n\nThis is optional. You can skip it and use local JSON only.").
			AddButtons([]string{"Configure Canvas", "Skip For Now"}).
			SetDoneFunc(func(buttonIndex int, buttonLabel string) {
				if buttonLabel == "Configure Canvas" {
					openCanvasSettings()
					return
				}
				showHome()
			})

		app.SetRoot(modal, true)
	} else {
		showHome()
		// With an unreadable token there's nothing to poll with, and starting
		// would replace the "needs reconnecting" status
		if !needsReconnect {
			startPolling()
		}
	}

	// Start program (the root was set above: the Canvas prompt on first run, else Home)
	if err := app.Run(); err != nil {
		panic(err)
	}
}
