models.go
=========

Purpose
-------

``models.go`` defines the main data structures used throughout VIO. These structs are the shared data format between the local JSON store, the Canvas API sync layer, and the UI views.

The model is intentionally small and compatible with the Instructure Canvas API. Canvas can provide courses and assignments, while the user can add local task data and extra course information.

Struct Documentation
--------------------

Student
~~~~~~~

.. code-block:: go

   type Student struct {
       Name   string `json:"name"`
       School string `json:"school"`
   }

Stores basic user profile information shown in the UI.

Fields:

``Name``
    The student's name.

``School``
    The student's school name.

Course
~~~~~~

.. code-block:: go

   type Course struct {
       ID           string   `json:"id"`
       Name         string   `json:"name"`
       Code         string   `json:"code"`
       Term         string   `json:"term,omitempty"`
       CanvasID     int      `json:"canvas_id,omitempty"`
       Workflow     string   `json:"workflow_state,omitempty"`
       Location     string   `json:"location,omitempty"`
       MeetingTimes []string `json:"meeting_times,omitempty"`
       Notes        string   `json:"notes,omitempty"`
   }

Represents an active course.

Canvas-backed fields:

``ID``
    Local string ID used by VIO. Canvas courses are stored as ``canvas-course-<id>``

``Name``
    Full course name

``Code``
    Short course code, such as ``COMP 123``

``Term``
    Academic term from Canvas, if available

``CanvasID``
    Original numeric Canvas course ID

``Workflow``
    Canvas workflow state, such as available

User-managed fields:

``Location``
    Optional class location entered by the user

``MeetingTimes``
    Optional list of meeting times entered by the user

``Notes``
    Optional course notes entered by the user

Assignment
~~~~~~~~~~

.. code-block:: go

   type Assignment struct {
       ID             string     `json:"id"`
       CourseID       string     `json:"course_id"`
       Name           string     `json:"name"`
       Description    string     `json:"description,omitempty"`
       DueAt          *time.Time `json:"due_at,omitempty"`
       UnlockAt       *time.Time `json:"unlock_at,omitempty"`
       LockAt         *time.Time `json:"lock_at,omitempty"`
       HasSubmitted   bool       `json:"has_submitted"`
       IsMissing      bool       `json:"is_missing"`
       IsLate         bool       `json:"is_late"`
       PointsPossible float64    `json:"points_possible,omitempty"`
       CanvasID       int        `json:"canvas_id,omitempty"`
   }

Represents an assignment from Canvas.

Important fields:

``CourseID``
    Links the assignment to a course in ``AppData.Courses``

``DueAt``
    Full date and time when the assignment is due

``UnlockAt`` and ``LockAt``
    Optional Canvas availability times

``HasSubmitted``
    True when Canvas reports a submission timestamp

``IsMissing`` and ``IsLate``
    Canvas submission status indicators

Task
~~~~

.. code-block:: go

   type Task struct {
       ID          string     `json:"id"`
       Title       string     `json:"title"`
       CourseID    string     `json:"course_id,omitempty"`
       Status      string     `json:"status"`
       StartsAt    *time.Time `json:"starts_at,omitempty"`
       DueAt       *time.Time `json:"due_at,omitempty"`
       Description string     `json:"description,omitempty"`

       Cadence     string     `json:"cadence,omitempty"`
       LastDone    *time.Time `json:"last_done,omitempty"`
       SnoozeUntil *time.Time `json:"snooze_until,omitempty"`
       Priority    string     `json:"priority,omitempty"`
   }

Represents a user-created task or reminder.

Tasks are not fetched from Canvas. They are local user data.

Common statuses:

- ``in_progress``
- ``overdue``
- ``complete``

``DueAt`` stores both date and time. A one-off task can become overdue automatically after its due time passes; a daily or weekly task never does. ``DueAt`` is optional: an undated task stays undated.

``Cadence`` is ``daily``, ``weekly`` or empty (a one-off task). ``LastDone`` is when a daily or weekly task was last done, and ``SnoozeUntil`` keeps a task out of Now until that day. All three are optional.

``Priority`` is ``low``, ``medium``, ``high`` or empty (none, the default; US-22).

Buckets
~~~~~~~

.. code-block:: go

   func Bucket(t Task, now time.Time) TaskBucket

Returns where a task belongs at ``now``: ``BucketNow``, ``BucketLater``, ``BucketBrainDump`` or ``BucketArchive``. The bucket is computed every time and never stored. Days are local calendar days. Rules, checked in order:

1. A done one-off task goes to Archive.
2. A task snoozed until a day after today goes to Later.
3. A one-off task with no due date goes to Brain Dump.
4. A daily or weekly task not yet done today (daily) or this Monday-to-Sunday week (weekly) goes to Now; one already done goes to Later.
5. A one-off task that is overdue or due within 7 days (by the end of the 7th day after today) goes to Now.
6. Any other one-off task goes to Later.

Laws B1 to B5 in ``docs/testing.md``.

Repeating and snoozing (US-39)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

.. code-block:: go

   func CheckOff(t *Task, now time.Time)            // x
   func UndoDone(t *Task, now time.Time) bool       // u
   func ToggleSnooze(t *Task, now time.Time) bool   // z
   func TaskStatus(t Task, now time.Time) string
   func DoneThisPeriod(t Task, now time.Time) bool
   func Snoozed(t Task, now time.Time) bool
   func NormalizeCadence(cadence string) string
   func IsRecurring(t Task) bool

``CheckOff`` records ``now`` as a daily or weekly task's ``LastDone``, and toggles a one-off task between complete and not complete (reopened past its due date, it is overdue). ``UndoDone`` clears ``LastDone`` if the task was checked off this period (today, or this week from Monday) and reports whether it did. ``ToggleSnooze`` snoozes a task until tomorrow's local midnight, or un-snoozes one that is snoozed, and reports whether it is snoozed afterwards. ``TaskStatus`` is the status shown on screen (``TaskInProgress``, ``TaskOverdue`` or ``TaskComplete``); a daily or weekly task is always in progress. Pages call these and keep no task logic of their own.

Home page (US-41)
~~~~~~~~~~~~~~~~~

.. code-block:: go

   func (d *AppData) NowList(now time.Time) []NowGroup
   func AssignmentInNowWindow(a Assignment, now time.Time) bool
   func (d *AppData) OlderMissed(now time.Time) int
   func (d *AppData) BucketCounts(now time.Time) map[TaskBucket]int
   func (d *AppData) NextClass(now time.Time) (AgendaItem, bool)
   func (d *AppData) NextDue(now time.Time) (NowItem, bool)
   func TaskDone(t Task, now time.Time) bool
   func (d *AppData) AssignmentCounts(now time.Time) (dueSoon, attention, undated int)
   func (d *AppData) WeeklyMeetings() (meetings, courses int)

``NowList`` is Home's hero: every task whose bucket is Now, plus every assignment in the Now window (``AssignmentInNowWindow``: not submitted, and due from midnight 14 days ago up to midnight after the 7th day ahead, in local calendar days; undated assignments never). Items come in ``NowGroup``\ s, one per course in course order with "no course" (``CourseIndex`` -1) last, and inside a group by due date (oldest first, undated last), then title, kind and ID, so the order never depends on the order things are saved in. Each ``NowItem`` carries its ``Kind`` (``ItemTask`` or ``ItemAssignment``), its index in ``Tasks`` or ``Assignments``, and its ID.

``OlderMissed`` counts unsubmitted assignments due before the window. ``BucketCounts`` counts tasks per bucket for the empty state. ``NextClass`` is the class today that is on now or starts next. ``NextDue`` is the soonest task or assignment due at or after now that isn't done (``TaskDone``: a one-off task marked complete, or a daily or weekly task done this period). ``AssignmentCounts`` and ``WeeklyMeetings`` give the School hub's summaries.

Laws B6, B7, M6 and M7 in ``docs/testing.md``.

Tasks page (US-46)
~~~~~~~~~~~~~~~~~~

.. code-block:: go

   var Buckets = []TaskBucket{BucketNow, BucketLater, BucketBrainDump, BucketArchive}
   func (d *AppData) BucketTasks(b TaskBucket, now time.Time) []NowItem
   func (d *AppData) GroupByCourse(items []NowItem) []NowGroup

``Buckets`` is the order ``Tab`` cycles through on the Tasks page. ``BucketTasks`` is every task whose bucket is ``b`` at ``now``, by priority (high, medium, low, none; ``PriorityItemLess``), then due date (oldest first, undated last), then title and ID. ``GroupByCourse`` splits a list into one ``NowGroup`` per course in course order, "no course" (``CourseIndex`` -1) last, keeping the order inside each group and leaving out empty groups. ``NowList`` groups its items with ``GroupByCourse`` too, but orders them by due date only: Home leaves priority out of its order.

Laws B8 and B9 in ``docs/testing.md``.

Priority and the user's assignment fields (US-22)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

.. code-block:: go

   type AssignmentMeta struct {
       Priority        string     `json:"priority,omitempty"`
       Started         bool       `json:"started,omitempty"`
       EstimateMinutes int        `json:"estimate_minutes,omitempty"`
       Note            string     `json:"note,omitempty"`
       OrphanedAt      *time.Time `json:"orphaned_at,omitempty"`
   }

   func NormalizePriority(p string) string
   func PriorityRank(p string) int
   func (m AssignmentMeta) Empty() bool
   func (d *AppData) Meta(id string) AssignmentMeta
   func (d *AppData) SetMeta(id string, m AssignmentMeta)
   func (d *AppData) DeleteAssignment(i int)
   func (d *AppData) AssignmentGroups(now time.Time) (attention, upcoming, done []int)

``AppData.AssignmentMeta`` holds what the user adds to an assignment, keyed by ``Assignment.ID`` (``canvas-assignment-<CanvasID>`` for synced ones, so manual assignments use it too). It is stored apart from ``Assignments``, which Canvas sync replaces, so sync never erases it. ``OrphanedAt`` is set by ``canvas.ReconcileMeta`` when the assignment leaves Canvas; the entry is dropped 30 days later unless it comes back. ``Started`` is a badge only: it doesn't change the assignment's state or group.

``NormalizePriority`` reads a stored priority ignoring case (anything unknown is none); ``PriorityRank`` orders high 3, medium 2, low 1, none 0. ``SetMeta`` stores an entry, or removes it when ``Empty``; ``DeleteAssignment`` removes an assignment and its entry. ``AssignmentGroups`` is the Assignments page's needs attention / upcoming / submitted groups, each ordered by priority, then due date (submitted newest first, undated last), then name and ID.

Law M8 in ``docs/testing.md``.

AppData
~~~~~~~

.. code-block:: go

   type AppData struct {
       Student     Student      `json:"student"`
       Courses     []Course     `json:"courses"`
       Assignments []Assignment `json:"assignments"`
       Tasks       []Task       `json:"tasks"`
       Notes       []Note       `json:"notes"`

       AssignmentMeta map[string]AssignmentMeta `json:"assignment_meta,omitempty"`
   }

The main data container for the app.

Everything shown in the UI is pulled from this structure. It is also the shape written to ``data.json``.
