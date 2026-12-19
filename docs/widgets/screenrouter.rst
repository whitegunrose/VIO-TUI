Screen Router Module
====================

Source file: ``internal/widgets/screenrouter.go``

Overview
--------

The router (US-41) switches between VIO's pages. The nav bar's six sections open with keys ``1`` to ``6``: Home, Tasks, School, Applications, Orgs and Misc (the Notes page). Pages opened from Home or the School hub get a ``returnTo`` callback that goes back there, so Esc always returns to where a page was opened from.

Types and Functions
-------------------

Router
~~~~~~

.. code-block:: go

   func NewRouter(app *tview.Application, data *model.AppData) *Router

Builds the router, the Canvas sync status line, the Home page and the Tasks page. ``main.go`` then calls ``SetCanvasSettings`` with the function the ``c`` key opens, and installs ``Capture`` with ``app.SetInputCapture``.

``Show(section Section)``
    Opens a section: Home (re-rendered each time, with the Now list focused), the Tasks page (on the Now bucket, in the order last chosen with ``g``), the School hub, the Applications or Orgs placeholder, or Notes.

``Refresh()``
    Re-renders Home from the data, and the Tasks page while it is on screen, keeping the selected row. ``main.go`` calls it after a Canvas sync and every 30 seconds so the Today strip and the buckets follow the clock.

``Status() *SyncStatus``
    The Canvas sync line shown at the right of every frame's nav bar.

Capture
~~~~~~~

.. code-block:: go

   func (r *Router) Capture(event *tcell.EventKey) *tcell.EventKey

The app-wide key handler (US-30 added ``?`` and ``q``). On a page that registered its keys (``keys.Register``) and isn't a text or form widget (``IsTyping``), ``?`` opens the key list (``showKeys``: the page's keys, then the global ones, in an overlay over the page; ``?`` or Esc closes it and focus goes back where it was) and ``q`` or ``Q`` quits. Forms, pop-ups and the key list itself never register, so ``?`` and ``q`` pass through there.

A digit from ``1`` to ``6`` (without Alt or Ctrl) opens that section, but only when both are true:

- focus is inside the page the router last put on screen. A page that shows a form, a pop-up or a detail page of its own sets it as the root, which moves focus out of the router's page, so digits are typed into the form instead;
- the focused widget isn't a text or form widget (``IsTyping``: input fields, text areas, dropdowns, checkboxes, forms, buttons and modals), so a digit typed in the Notes editor or a page's text field stays text.

Otherwise the event passes through unchanged.

ShowOverlay
~~~~~~~~~~~

.. code-block:: go

   func ShowOverlay(app *tview.Application, page tview.Primitive, box tview.Primitive, width, height int) (close func())

Draws ``box`` centered over ``page`` (the page stays visible around it) and focuses it. ``close`` puts ``page`` back as the root with focus where it was. The ``?`` key list uses it; US-24's search and US-23's command bar are meant to as well.
