# VIO-TUI decisions

Settled decisions from planning in Chat. Newest first. Each entry: date, story, the decision, and why. `CLAUDE.md` lists only the ones that most often affect code; this file is the full record. When a decision is reversed, don't delete it: add a new entry and mark the old one "Replaced by …".

Format:

```
## YYYY-MM-DD · US-xx · <short title>
Decision: …
Why: …
Affects: <packages, laws, files>
```

---

## 2026-12-18 · US-30 · Key registry and the ? overlay
Decision:
- Every page declares its keys once, as a `[]keys.Binding` next to its code; the footer and the `?` overlay are both built from it. Pages with modes give one list per mode.
- `?` and `q` work on every page that registered its keys, handled once in `Router.Capture`, and never while typing (text fields, text areas, dropdowns, checkboxes, forms, buttons, pop-ups). `q` replaces the per-page quit keys, so it now also quits from the calendar, courses, notes, assignments, the day schedule and detail pages. `1`–`6` keep the US-41 rule (only on pages the router opened); the overlay lists them only there.
- The global list holds only keys that exist: `/` (US-24) and `:` (US-23) join it when they are built. Esc stays a page key, because it means "back" on some pages and "home" on others.
- tview can't report the current root, so pages register their root under a stable name (`keys.Register`); `?` finds the registered page that has focus. Forms and the Canvas settings page don't register: `?` is typed there, and their own instructions stay.
Why: Settled while building US-30; the plan was written before the US-41 router, which already owns the app-wide key handler.
Affects: new `internal/keys`, `internal/widgets` (router, overlay, Home, Tasks, School), every `internal/views` page's footer, `internal/views/detail`

## 2026-12-18 · US-22 · Priority order after the Tasks page rework
Decision:
- The 2026-11-20 rule "priority, then due date inside each Tasks column" now applies to the Tasks page's buckets (US-46): inside every bucket, and inside each course group when `g` groups them, tasks sort by priority (high, medium, low, none), then due date. Laws B8 and B9 say so; the order strip reads "by priority, due" / "by course".
- Home's Now list keeps due-date order inside each course group (law B6 unchanged); its rows show the priority and `▶ started` badges.
- `e` on any assignment opens its form: the full form (Canvas-style fields plus your notes) for a manual one, the notes form (priority, started, estimate, note) for a Canvas one, on the assignment page, the Assignments page and Home. Deleting a manual assignment deletes its notes; Canvas assignments still can't be deleted.
- The user's assignment fields live in `AppData.AssignmentMeta`, keyed by `Assignment.ID`; `canvas.ReconcileMeta` runs in `main.go` next to `KeepManual`, only after a successful sync (law C3).
Why: Asked while building US-22: the plan was written before US-46 replaced the Tasks columns, and it didn't mention Home.
Affects: `internal/model` (priority.go, tasklist.go), `internal/store` (normalize; law S8), `internal/canvas` (`ReconcileMeta`), `internal/dates` (`ParseDuration`; laws D6, D7), assignments and tasks views, `internal/widgets`, `main.go`; laws B8, B9 changed, M8 added

## 2026-12-18 · US-46 · Tasks page by bucket
Decision:
- Key `2` opens the Tasks page on Now. `Tab` cycles Now, Later, Brain Dump, Archive, each with its count; the three status columns (in progress / overdue / complete) are gone.
- `g` switches every bucket between by due date and grouped by course. The choice lasts while VIO runs and is back to due-date order on the next launch; it is not saved.
- Tasks only: assignments stay on Home and the Assignments page.
- The page is built on the shared frame in `internal/widgets` (the frame lives there, so a page in `views/tasks` couldn't use it without an import cycle). The task form and task detail page stay in `views/tasks`.
- After the task form saves, the page shows the bucket the task landed in. After `x` / `u` / `z` moves a task out of the bucket, the footer says where it went. Returning from a task's detail page keeps the bucket.
Why: Matches Home's buckets and the Notion workflow; plan approved 2026-12-18.
Affects: `internal/model` (tasklist.go; `NowList` now groups with `GroupByCourse`), `internal/widgets` (taskspage, router), `internal/views/tasks` (old page removed); laws B8, B9

## 2026-12-15 · US-41 · Home's Now list includes assignments
Decision:
- Home replaces the five-pane dashboard. Its hero is the Now list: tasks in the Now bucket **and** assignments not yet submitted that are due from midnight 14 days ago to the end of the 7th day ahead (local calendar days, as in the task buckets). Undated assignments stay off Home and list on the Assignments page as "no due date yet". Older missing or overdue assignments are counted under the list, pointing to `a`.
- Groups are by course (in course order, "No course" last) until categories arrive in US-40.
- `x`, `u` and `z` work on tasks only. On an assignment they show "Assignments can't be checked off or snoozed here" and change nothing; Canvas assignments stay read-only, and assignments can't be snoozed.
- The Next due strip shows the item's name and time, not its course: the name usually says the course.
- Keys `1`–`6` open Home, Tasks, School, Applications, Orgs and Misc (Notes) from any page the router opened, except while typing or with a form or pop-up on screen. `3` opens a temporary School hub until US-42; `4` and `5` show a one-line message until US-43 / US-44. `+` opens the existing task form until US-40's add bar.
- The muted text color changes from `#565f89` to `#8089b3`, which stays readable on transparent terminal backgrounds.
- VIO is keyboard-only, now and later: no mouse support will be added. The strips are labels for their keys, not click targets.
Why: With the real data, every to-do was a Canvas assignment and every task was done, so a tasks-only Now list showed nothing while six assignments needed attention. 14 days back catches recent misses that might still be turned in without listing the whole semester. `#565f89` measured about 2.9:1 against the dark background.
Affects: `internal/model` (home.go), `internal/widgets` (frame, home, school, router; dashboard removed), `internal/theme`, `main.go`, `CLAUDE.md`; laws B6, B7, M6, M7

## 2026-12-15 · (health) · macOS checks move to a weekly workflow
Decision: CI (`ci.yml`) runs Linux and Windows only, on every push and PR. The macOS checks (gofmt, vet, build, test) move to `.github/workflows/macos.yml`, run Mondays at 09:47 UTC and on demand. A failed run opens a "macOS check failed" issue, or comments on the open one, saying to re-run when no runner was assigned. Replaces the macOS part of the 2026-12-14 "Go 1.26, macOS CI on main only" entry.
Why: Running macOS only on pushes to `main` still turned `main` red: the merges of PRs #12 and #14 failed because GitHub never assigned a macOS runner, with no test failing. VIO is developed and tested on a Mac every session, so a weekly macOS check loses little.
Affects: `.github/workflows/ci.yml`, `.github/workflows/macos.yml`, `docs/testing.md`

## 2026-12-15 · US-39 · Repeating tasks and snooze
Decision:
- The task form gets a **Repeats** field (One-off / Daily / Weekly), and its Due field is optional: left empty, the task has no due date.
- `x` on a daily or weekly task records `LastDone` instead of completing it; on a one-off task it still toggles complete. `u` undoes a daily or weekly task's check-off for the current period by clearing `LastDone` (the earlier done time isn't kept, since the bucket is the same either way). `z` snoozes any task until tomorrow (local midnight); `z` on a task that is already snoozed un-snoozes it.
- A daily or weekly task is never overdue or complete: `normalizeAppData` keeps its status `in_progress`, and the pages show it in progress with a repeat badge.
- `normalizeAppData` cleans cadence to `daily`, `weekly` or empty (anything else means one-off) and drops a `LastDone` or `SnoozeUntil` that JSON can't save.
Why: Settled while planning US-39. The story didn't say how cadence is set, and the form required a due date, which made undated tasks (and routines) impossible to create.
Affects: `internal/model` (repeat.go, bucket.go), `internal/store` (normalize), tasks, schedule and calendar views, dashboard; laws B4, B5, S7

## 2026-12-15 · US-22, US-23, US-24, US-30 · Phase 3 plan approved
Decision: Phase 3 is built in the order US-22 (assignment overlay + task priority) → US-30 (key registry + `?` overlay) → US-24 (`/` search) → US-23 (`:` command bar), with the designs in the 2026-11-20 entries. It is built after US-39 and US-41 and before US-40 and US-42, since US-40's quick-add is the first slice of US-23 and US-42's Prioritized view needs US-22's priority. Time estimates also accept half hours and minutes (`1.5h`, `45m`), still stored as minutes.
Why: Approved after reviewing the plan; the order follows the stories' dependencies.
Affects: `internal/model`, `internal/store`, `internal/canvas`, `internal/dates` (`ParseDuration`), new `internal/sift`

## 2026-12-15 · US-34, US-35, US-36, US-45 · VIO is a personal project
Decision: VIO is built for my own use only. US-34 (Homebrew / release packaging), US-35 (Canvas token in the OS keychain) and US-36 (Canvas OAuth research) are dropped; the token stays AES-GCM encrypted in `config.json`. Canvas sync stays optional, alongside entering everything by hand: new story US-45 makes every kind of data Canvas brings in (courses, assignments and their submitted / missing / late state and dates) enterable by hand. The early commits with `Co-Authored-By` trailers stay as they are; `main`'s history is not rewritten.
Why: My call: with one user, packaging, a keychain library and OAuth add work and a dependency for no benefit, and the app has to be fully usable without Canvas.
Affects: `CLAUDE.md` (Current decisions); replaces the 2026-11-19 US-34 entry and the keychain and OAuth direction in the 2026-11-24 Canvas auth entry

## 2026-12-14 · (health) · Weekly vulnerability check and Dependabot
Decision: The weekly Fuzz workflow also runs `govulncheck ./...`; if VIO's code reaches a known vulnerability, the run opens a "Vulnerability check failed" issue (or comments on the open one), alongside the existing "Fuzz run failed" issue. Dependabot opens one grouped PR a week for Go modules (`/src`) and one for GitHub Actions. A Dependabot PR that adds a new module to `go.mod` still needs my OK, like any new dependency.
Why: Keeps dependencies and the toolchain from falling behind again (Go 1.24 had gone out of support unnoticed), and surfaces security fixes without a manual check.
Affects: `.github/workflows/fuzz.yml`, `.github/dependabot.yml`, `docs/testing.md`

## 2026-12-14 · (health) · Go 1.26, macOS CI on main only, fuzz failures open an issue
macOS part replaced by "macOS checks move to a weekly workflow" (2026-12-15).
Decision: The module targets Go 1.26, with `toolchain go1.26.12` in `go.mod` so CI and local builds use a patched release; dependencies updated (tcell v2.13.10, tview v0.42.0, x/sys, x/term, x/text; adds the indirect `clipperhouse/uax29/v2` that go-runewidth now needs). CI runs Linux and Windows on every push and PR, and adds macOS only on pushes to `main` (and manual runs of `main`). The weekly fuzz workflow opens a "Fuzz run failed" issue when a target fails, or comments on the open one. GitHub Actions moved to checkout v7, setup-go v7 and upload-artifact v7 (Node 24).
Why: Go 1.24 no longer gets security fixes. macOS runners were often never assigned, which marked runs red with no test failing. The Nov 30 fuzz failure went unnoticed for two weeks. Node 20 actions are deprecated.
Affects: `src/go.mod`, `src/go.sum`, `.github/workflows/ci.yml`, `.github/workflows/fuzz.yml`, `CLAUDE.md`, `README.md`, `docs/testing.md`

## 2026-12-14 · US-38 · Task buckets are derived; undated tasks stay undated
Decision: A task's bucket (Now, Later, Brain Dump, Archive) is computed by `model.Bucket(task, now)` from its fields and never stored. US-38 adds the optional task fields `Cadence`, `LastDone` and `SnoozeUntil` that the rules need; US-39 adds the keys that set them. `normalizeAppData` no longer gives an undated task a sample due date, so undated tasks land in Brain Dump. A daily or weekly task already done this period goes to Later.
Why: Follows the Notion home page, where Bucket is a formula and dailies reset themselves. The sample date made Brain Dump impossible to reach.
Affects: `internal/model` (bucket.go), `internal/store` (normalize); laws B1–B3, S6

## 2026-11-24 · (workflow) · Claude Chat builds; Claude Code retired
Decision: Claude Code is no longer used. Claude Chat plans and also writes the code and tests in this repo, from a plan I approve. The other rules stay: Claude never commits or pushes, no Claude attribution anywhere, one branch per story merged through a PR that I run. Replaces "Chat decides, Claude Code builds" (below).
Why: My call: one place for planning and building.
Affects: `CLAUDE.md` (intro, rule 4, How a build session runs), `docs/workflow.md`

## 2026-11-24 · US-35, US-36, US-37 · Canvas auth: current design and direction
Keychain (US-35) and OAuth (US-36) replaced by "VIO is a personal project" (2026-12-15): both dropped.
Decision: Today the personal access token is stored AES-GCM encrypted in `config.json` (file mode 0600) with a key derived from username + hostname, so the config isn't portable between machines. OAuth sign-in is to be explored later. Moving the token to the OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service), with the encrypted file kept as a fallback, is recommended but not yet approved.
Why: The file key is built from values that aren't secret, so it mainly guards against the file being copied elsewhere; the keychain encrypts the token with the user's login and, on macOS, limits which apps can read it. OAuth needs a developer key from each school's Canvas admin (or a global key from Instructure) and short-lived tokens with refresh.
Affects: `internal/store/config.go`, the Canvas settings page. Stories: US-37 (startup crash), US-35 (keychain; library needs approval, new `go.mod` dependency), US-36 (OAuth research). Order: US-37 next, then US-35.

## 2026-11-24 · (workflow) · Branches and pull requests
Decision: One branch per story, named `us-xx-short-name`, from an up-to-date `main`. Work merges into `main` through a pull request; I run every git step, and Claude Code's Git commands block includes the push, PR and post-merge cleanup commands.
Why: Keeps each story reviewable on its own, and I stay the only author on the repo.
Affects: `CLAUDE.md` (Branches and merging), `docs/workflow.md`

## 2026-11-24 · US-32 · Go's built-in fuzzer only
Decision: Property-based and fuzz tests use Go's `testing.F`. No third-party property-testing library (e.g. `pgregory.net/rapid`).
Why: The built-in fuzzer already covers every law and needs no new dependency.
Affects: `docs/testing.md`, every `fuzz_test.go`

## 2026-11-24 · (workflow) · Chat decides, Claude Code builds
Replaced by "Claude Chat builds; Claude Code retired" (2026-11-24).
Decision: Planning, the VIO Feature Roadmap and study guides live in Claude Chat. Claude Code builds from a handoff spec and never commits or pushes; I run git myself. No Claude attribution in any commit, PR or file. Rules Claude Code must follow live in `CLAUDE.md` or committed `docs/`, never only in `aidlc-docs/`.
Why: Claude Code can't see Chat history; `aidlc-docs/` is gitignored.
Affects: `CLAUDE.md`, `docs/workflow.md`

## 2026-11-20 · US-24 · Fuzzy matcher written in-house
Decision: Search (`/`) uses our own fuzzy matcher, `internal/sift`. No new dependency.
Why: Keeps `go.mod` small; a prototype scored well and ran ~5 µs per item.
Affects: new package `internal/sift` (when US-24 is built)

## 2026-11-20 · US-22 · Assignment overlay details
Decision:
- Overlay entries whose assignment leaves Canvas are kept 30 days (`orphaned_at` stamp, cleared if the assignment comes back), stamped only after a fully successful sync.
- Estimate is in hours, typed like `+2h`, `2h` or `in 2 hours`; stored as minutes. (Replaced by "Phase 3 plan approved" (2026-12-15): half hours and minutes are allowed too.)
- "Started" is a badge only; it doesn't change an assignment's state or group. Its look is provisional.
- Default order inside each Assignments group and Tasks column: priority high → medium → low → none, then due date.
Why: Settled while planning Phase 3.
Affects: `internal/model`, `internal/store` (normalize), `internal/canvas` (sync), assignments and tasks views

## 2026-11-20 · US-18 · Undated Canvas assignments stay undated
Decision: An assignment with no due date in Canvas keeps no due date until the professor sets one; the next sync picks it up. The Assignments page lists them last under Upcoming as "no due date yet".
Why: `normalizeAppData` used to give them a sample date, which showed fake deadlines.
Affects: `internal/store` (normalize), Assignments page; law S4, `TestNormalizeKeepsUndatedAssignment`

## 2026-11-20 · US-32 · Fuzz/property-based testing with Go's built-in fuzzer
Decision: Core logic is checked by laws in `fuzz_test.go` per package, using `testing.F`; seeds run in CI on every push, full fuzzing weekly in `.github/workflows/fuzz.yml`.
Why: Parsers and normalizers take arbitrary user and Canvas input; fuzzing found eight real bugs on day one.
Affects: `docs/testing.md`

## 2026-11-19 · US-22 · Task priority is optional per task
Decision: Priority applies to personal tasks as well as Canvas assignments, so both lists sort the same way, but it is optional on each task. Canvas has no priority field, so it's a VIO-only field: assignments get it through the US-22 overlay, tasks through an optional `Priority` field. Levels: none / low / medium / high. Unset is the default and sorts last (see the 2026-11-20 US-22 entry).
Why: Open question 1 in the roadmap plan.
Affects: `internal/model`, `internal/store` (normalize), tasks views.

## 2026-11-19 · US-34 · Homebrew release deferred
Replaced by "VIO is a personal project" (2026-12-15): US-34 is dropped.
Decision: GoReleaser + Homebrew tap is deferred until VIO has a tagged release.
Why: Homebrew needs a stable tagged release (VIO has none yet) and a `vio --version` for the formula's test; the official `homebrew/core` also needs about 225 stars. The plan when US-34 starts: add `vio --version`, tag `v0.1.0`, publish a from-source formula in a `whitegunrose/homebrew-tap` repo, then automate with GoReleaser.
Affects: nothing until US-34 is picked up.

## 2026-11-19 · US-33 · Crash-safe saves
Decision: All app files are written through `store.writeFileAtomic`; each `data.json` save keeps a `data.json.bak`; a corrupt file offers a restore.
Why: All of a student's tasks and notes live in `data.json`.
Affects: `internal/store/atomic.go`, `recover.go`

## 2026-11-18 · US-05 · Canvas sync keeps local work
Decision: Sync replaces Canvas assignments wholesale but keeps manual assignments (`Assignment.Manual`), the user's course fields (location, meetings, notes) and the live task and note lists. Canvas assignments are read-only in VIO.
Why: A sync must never lose something the user typed.
Affects: `internal/canvas`, `main.go`; law C2
