main.go
=======

Purpose
-------

``main.go`` is the entry point for VIO. It loads cached local JSON data, loads optional Canvas configuration, builds the page router and Home, and starts the terminal application. It also owns the Canvas background sync loop so the app can update courses and assignments without blocking the interface.

Imports and Dependencies
------------------------

This file connects several internal packages:

- ``internal/store`` loads and saves local JSON data and Canvas settings
- ``internal/canvas`` syncs active Canvas courses and assignments
- ``internal/views/settings`` renders the Canvas settings screen
- ``internal/widgets`` builds Home, the shared page frame and the router that opens every page
- ``tview`` provides the terminal UI application and modal widgets

Function Documentation
----------------------

main
~~~~

.. code-block:: go

   func main()

Starts the full VIO application.

How it works:

1. Loads local app data from ``data.json`` with ``store.LoadAppData``
2. Loads Canvas settings with ``store.LoadCanvasConfig``
3. Creates a new ``tview.Application``
4. Builds the ``widgets.Router`` (and with it Home) and installs its ``Capture`` as the app-wide key handler, so ``1`` to ``6`` switch pages
5. Sets up helper closures for refreshing Home, Canvas syncing, polling, and settings
6. Gives the router the Canvas settings opener with ``router.SetCanvasSettings``
7. Shows a first-run Canvas setup modal if no Canvas config exists
8. Starts the TUI event loop with ``app.Run``

Important internal helpers inside ``main``:

``refreshHome``
    Is ``router.Refresh``: Home redraws after data changes.

``syncNow``
    Starts a background goroutine that calls ``canvas.SyncCoursesAndAssignments``. On success, it replaces the in-memory data, saves the updated cache with ``store.SaveAppData``, refreshes Home, and updates the Canvas sync status message.

``startPolling``
    Restarts the Canvas polling loop. If valid Canvas credentials exist, it immediately syncs once, then syncs again every configured interval. The default interval is 5 minutes.

``showHome``
    Opens Home with ``router.Show(widgets.SectionHome)``.

``openCanvasSettings``
    Opens the Canvas settings page. Saving from this page stores the new config, restarts polling, and returns to Home. Canceling returns to Home without changing settings.

Notes
-----

The app loads cached JSON first, then syncs Canvas in the background. This makes startup fast and allows the app to still be usable if Canvas is unavailable.
