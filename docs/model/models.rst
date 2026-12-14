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
   }

Represents a user-created task or reminder.

Tasks are not fetched from Canvas. They are local user data.

Common statuses:

- ``in_progress``
- ``overdue``
- ``complete``

``DueAt`` stores both date and time. A task can become overdue automatically after its due time passes. ``DueAt`` is optional: an undated task stays undated.

``Cadence`` is ``daily``, ``weekly`` or empty (a one-off task). ``LastDone`` is when a daily or weekly task was last done, and ``SnoozeUntil`` keeps a task out of Now until that day. All three are optional.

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

Laws B1 to B3 in ``docs/testing.md``.

AppData
~~~~~~~

.. code-block:: go

   type AppData struct {
       Student     Student      `json:"student"`
       Courses     []Course     `json:"courses"`
       Assignments []Assignment `json:"assignments"`
       Tasks       []Task       `json:"tasks"`
   }

The main data container for the app.

Everything shown in the UI is pulled from this structure. It is also the shape written to ``data.json``.
