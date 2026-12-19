Home Page and Page Frame
========================

Source files: ``internal/widgets/frame.go``, ``internal/widgets/home.go``, ``internal/widgets/taskspage.go``, ``internal/widgets/school.go``

Overview
--------

Home (US-41) replaces the five-pane dashboard. Every page built on the shared frame has the same layout:

1. the nav bar: the six sections with their keys, the current one highlighted, and the Canvas sync status on the right (``NavText``);
2. optional slim strips;
3. the hero, which gets the rest of the screen and the starting focus;
4. a footer with key hints and one status message.

``Frame(active, status, strips, hero, footer)`` builds it. Home, the Tasks page, the School hub and the Applications / Orgs placeholders use it.

Home
----

Strips: ``+ add task``, ``Next class`` (``NextClassText``: the class on now, or the next one today), ``Next due`` (``NextDueText``: the soonest task or assignment that isn't done, name and time only) and ``t today``.

Hero: the Now list from ``model.AppData.NowList``. Each group starts with a heading row (``GroupHeading``: the course's short code in its color and its full name, or "No course"); headings and the blank rows between groups are skipped by the cursor. Each item row (``NowRowText``) shows a dot (red when overdue or missing), the title with its priority badge (and ``▶ started`` on an assignment, US-22), whether it is a task or an assignment, when it is due (``DueWhen``) and its state or repeat badges. Under the list, ``OlderMissedText`` counts missing or overdue assignments too old for the window. With nothing in Now the hero shows ``EmptyNowText`` with the Later, Brain Dump and Archive counts.

Keys: Enter opens the selected task or assignment; ``x`` / ``u`` / ``z`` check off, undo or snooze a task (on an assignment they show a message and change nothing); ``e`` edits a task or a manual assignment, or your notes on a Canvas assignment; ``+`` adds a task; ``t`` opens today's schedule; ``a`` the Assignments page; ``c`` Canvas settings; ``q`` quits. When a checked-off or snoozed item leaves the list, the cursor stays at the same place.

Tasks page
----------

Key ``2`` opens the Tasks page (US-46) on the Now bucket. Strips: the bucket tabs with their counts, the current one highlighted (``BucketTabsText``), and the order (``TaskOrderText``).

Hero: one bucket's tasks from ``model.AppData.BucketTasks``. ``Tab`` moves to the next bucket (``NextBucket``: Now, Later, Brain Dump, Archive, then Now again). Tasks are ordered by priority, then due date (US-22). ``g`` switches between one list, where each row names its course, and grouped by course (``model.AppData.GroupByCourse``) with the same headings as Home; ``TaskOrderText`` says which. The router builds the page once, so the grouping stays while VIO runs and is off again on the next launch. Rows (``TaskRowText``) show a dot (green check when done, red when overdue), the title and its priority badge, the course, when it is due and the repeat or snooze badges. An empty bucket shows one line saying what lands there.

Keys: Enter opens the task; ``x`` / ``u`` / ``z`` check off, undo or snooze it, and when that moves it to another bucket the footer says where; ``+`` / ``e`` / ``-`` add, edit and delete, and after the form the page shows the bucket the saved task landed in; ``j`` / ``k`` move; Esc goes Home; ``q`` quits. Assignments are not on this page.

School hub
----------

Key ``3`` opens a list of Calendar, Courses, Assignments and Today's schedule with a one-line summary each (``SchoolHubLines``). It is temporary: US-42 replaces it with a School page grouped by semester.

Placeholders
------------

Keys ``4`` and ``5`` open the frame with a one-line message until Applications (US-43) and Orgs (US-44) are built.
