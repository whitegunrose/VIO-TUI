# VIO-TUI testing

The committed testing guide. It carries over the parts of the local testing strategy (`aidlc-docs/design-artifacts/testing_strategy.md`, gitignored) that anyone working on the repo must follow. When a law is added, changed or found broken, update the table here in the same change.

## What we protect first

| Risk | Where |
|---|---|
| Losing or corrupting `data.json` | `internal/store` |
| Wrong due dates | `internal/dates`, the forms |
| Wrong class times or missed overlaps | `internal/model` (meetings, agenda) |
| Sync losing local work | `internal/canvas`, `main.go` |
| Crashing on bad input (hand-edited files, odd Canvas responses, typos) | every parser |
| Leaking the Canvas token | `internal/store/config.go` |

## Layers

| Layer | Run with |
|---|---|
| Unit and table-driven tests | `go test ./...` |
| Fuzz / property-based tests: one `fuzz_test.go` per package; seeds run with every `go test` | `go test -run '^$' -fuzz '^FuzzName$' -fuzztime 60s ./internal/<pkg>` (one target at a time) |
| Integration with fakes: Canvas against `httptest`, store in `t.TempDir()` | `go test ./internal/canvas ./internal/store` |
| Race checker | `go test -race ./...` |
| Smoke test, by hand before a release: open VIO, add and complete a task, sync Canvas, quit, reopen | manual |

Not unit-tested on purpose: `internal/views` and `main.go` wiring. Keep logic out of them.

## Laws

A law is a rule that must hold for every input, checked by a fuzz target. Give each new law the next ID for its package (D = dates, M = model, S = store, C = canvas; B = task buckets, in `model`) and write the ID in a comment in the test.

| # | Law | Test |
|---|---|---|
| D1 | `dates.Parse` never panics | `FuzzParse` |
| D2 | A parsed date is in the local time zone, on a whole minute | `FuzzParse` |
| D3 | What a form displays (`2026-11-20 17:00`) reads back unchanged | `FuzzLayoutRoundTrip` |
| D4 | Any month/day that exists can be typed without a year and gives the next one | `FuzzMonthDay` |
| D5 | A date with a time lands on that day at that clock time, including DST change days | `FuzzMonthDay`, `TestParseOnDSTChangeDays` |
| D6 | `dates.ParseDuration` never panics; a result is whole minutes from 0 to 999 hours, and `Nh` reads as N×60 | `FuzzDuration`, `TestParseDurationUS22` |
| D7 | What `FormatDuration` writes (`2h`, `1.5h`, `45m`), `ParseDuration` reads back unchanged | `FuzzDuration`, `TestFormatDurationUS22` |
| M1 | `ParseMeeting` never panics | `FuzzParseMeeting` |
| M2 | A parsed meeting has days in week order, no repeats, and ends after it starts | `FuzzParseMeeting` |
| M3 | A meeting round-trips through the editor text | `FuzzParseMeeting` |
| M4 | Overlap detection is symmetric and ignores back-to-back classes | `FuzzMeetingConflicts` |
| M5 | A day's agenda is in time order and only holds that day's items | `FuzzAgendaOrder` |
| S1 | Normalizing is idempotent and reports no change on clean data | `FuzzNormalize` |
| S2 | After normalizing, IDs are unique and every course reference is real | `FuzzNormalize` |
| S3 | Loading any bytes never panics; an unreadable file is reported and left untouched; save then load gives the same data | `FuzzLoad` |
| S4 | An assignment with no due date stays undated | `FuzzNormalize`, `TestNormalizeKeepsUndatedAssignment` |
| S5 | Loading any `config.json` bytes never panics; a file that can't be used (bad JSON, or a token that won't decrypt) is reported as `UnreadableConfigError` and left untouched; save then load gives the same config | `FuzzLoadCanvasConfig`, `TestLoadCanvasConfigDifferentKeyUS37` |
| S6 | A task with no due date stays undated | `FuzzNormalize`, `TestNormalizeKeepsUndatedTaskUS38` |
| S7 | After normalizing, a task's cadence is daily, weekly or empty, a daily or weekly task is in progress (never overdue or complete), and a done or snooze time is one JSON can save | `FuzzNormalize`, `TestNormalizeCadenceUS39`, `TestNormalizeDropsUnsavableRepeatTimesUS39` |
| S8 | After normalizing, every task and overlay priority is low, medium, high or empty, every overlay estimate is from 0 to 999 hours, an orphan stamp is one JSON can save, and no overlay entry is keyless or empty | `FuzzNormalize`, `TestNormalizeAssignmentMetaUS22` |
| B1 | Every task is in exactly one bucket: `model.Bucket` returns Now, Later, Brain Dump or Archive | `FuzzBucket` |
| B2 | `Bucket` never panics and gives the same answer for the same task and instant, whatever location the time carries | `FuzzBucket` |
| B3 | A task snoozed until a day after today is never in Now | `FuzzBucket`, `TestBucketRulesUS38` |
| B4 | A daily task checked off is not in Now for the rest of that day, and is in Now all of the next day, including DST change days | `FuzzBucket`, `TestRepeatOnDSTChangeDaysUS39` |
| B5 | A weekly task checked off stays out of Now until the Monday after, and is in Now from that Monday's midnight | `FuzzBucket`, `TestRepeatOnDSTChangeDaysUS39` |
| B6 | The Now list holds exactly the tasks in the Now bucket plus every unsubmitted assignment in the Now window, each once, grouped in course order ("no course" last) and by due date inside a group; its order doesn't depend on the order things are saved in | `FuzzNowList`, `TestNowListGroupsAndOrderUS41` |
| B7 | A submitted, undated or out-of-window assignment is never in the Now list; the window runs from midnight 14 days back to midnight after the 7th day ahead, also across DST changes | `FuzzNowList`, `TestAssignmentNowWindowUS41`, `TestAssignmentNowWindowOnDSTChangesUS41` |
| B8 | The Tasks page's four bucket lists together hold every task exactly once, each in the bucket `Bucket` gives it, ordered by priority (high, medium, low, none), then due date (undated last), then title and ID; the order doesn't depend on the order tasks are saved in | `FuzzBucketTasks`, `TestBucketTasksUS46`, `TestPriorityOrderTasksNotHomeUS22` |
| B9 | Grouping a bucket list by course keeps every item once, puts groups in course order ("no course" last) with none empty, each item in its own course's group, and keeps the priority and due-date order inside a group | `FuzzBucketTasks`, `TestBucketTasksUS46` |
| M6 | `NextClass` never returns a class that has ended, and no other class today that hasn't ended starts before it | `FuzzNextClass`, `TestNextClassUS41` |
| M7 | `NextDue` returns a task or assignment that isn't done and is due at or after now, with nothing like that due before it | `FuzzNextDue`, `TestNextDueUS41` |
| M8 | The Assignments page's groups (needs attention, upcoming, submitted) hold every assignment once, in the right group, ordered by the user's priority, then due date (oldest first, submitted newest first, undated last), then name and ID; the order doesn't depend on the order assignments are saved in | `FuzzAssignmentGroups`, `TestAssignmentGroupsUS22` |
| C1 | Reading a `Link` header never panics, and the next URL comes from inside it | `FuzzNextLink` |
| C2 | Merging keeps Canvas's course list and order, and each course keeps the user's room, meetings and notes | `FuzzMergeCourses` |
| C3 | After a successful sync, overlay entries for assignments still present lose their orphan stamp; one whose assignment is gone is stamped with the sync time (or keeps its stamp) and is dropped 30 days after it; nothing else changes and the map passed in is untouched | `FuzzReconcileMeta`, `TestReconcileMetaUS22` |

Laws still without a fuzz test:

- Sync is all-or-nothing: a failed sync leaves `AppData` unchanged (example test only: `TestSyncErrorLeavesDataUnchanged`).
- A failed save leaves the previous `data.json` intact (example test only).
- `KeepManual` keeps every manual assignment and no stale Canvas one, for any mix.

## Rules

- Use Go's built-in fuzzer (`testing.F`). No third-party property-testing library.
- New parsing, normalizing, merging or ordering code comes with at least one law and a fuzz target, plus example tests for the cases the spec names.
- When the fuzzer finds a failing input, Go saves it under `internal/<pkg>/testdata/fuzz/<FuzzName>/`. Copy it into the target's `f.Add` seeds with a comment saying what it found, so it runs on every `go test`.
- Every bug fix gets a regression test that fails on the old code.
- Never delete, skip or weaken a test or a law to get green. If a bug can't be fixed right away, ask first; an approved skip names this file and the fix removes it.
- Daylight-saving bugs show up only in a zone with DST: fuzz with `TZ=America/Los_Angeles`.
- A new fuzz target is also added to the matrix in `.github/workflows/fuzz.yml`.

## CI

- `.github/workflows/ci.yml` (every push and PR): `gofmt -l`, `go vet`, `go build`, `go test` on Linux and Windows; `go test -race` on Linux.
- `.github/workflows/macos.yml` (Mondays 09:47 UTC, and on demand with `gh workflow run macos.yml`): the same checks on macOS. A failure opens a "macOS check failed" issue (or comments on the open one); if the log says no runner was assigned, nothing in VIO failed: re-run it.
- `.github/workflows/fuzz.yml` (Mondays 09:17 UTC, and on demand): each fuzz target for 60s in `America/Los_Angeles`; a failing input is uploaded as an artifact, and a "Fuzz run failed" issue is opened (or commented on, if one is already open). The same run checks for known vulnerabilities with `govulncheck`; a finding opens a "Vulnerability check failed" issue the same way.
- `.github/dependabot.yml`: every Monday, one grouped PR for Go module updates and one for GitHub Actions updates.
