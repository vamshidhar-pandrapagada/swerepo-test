---
id: ADR-20261208-4de5
title: Add the cron-service service
status: ACCEPTED            # PROPOSED | ACCEPTED | SUPERSEDED | REJECTED
date: 2026-12-08
scopes: ["services/cron-service"]  # files or folders this decision governs
invariants: []              # SeamSpec rule ids that enforce it, if any
supersedes: null
superseded_by: null
---

# ADR-20261208-4de5: Add the cron-service service

## Context

swerepo-test started as one Python project at the root. It is a trial repository for SWERepo 0.5's Go support and its
`swerepo add service`, and it needs a place for scheduled jobs that runs on its own, apart from the Python project.
What the jobs are, and how they are scheduled, isn't decided yet.

## Decision

1. Add `cron-service` as a Go module in `services/cron-service` (module
   `github.com/vamshidhar-pandrapagada/swerepo-test/services/cron-service`), started with
   `swerepo add service cron-service --lang go`. It starts as a scaffold that prints a greeting, with one test.
2. It is a listed project: CI runs its own `lint-services-cron-service` (gofmt, golangci-lint) and
   `test-services-cron-service` (`go test ./...`) jobs, `ci-ok` waits for both, the root's pytest leaves its folder out,
   and Dependabot proposes its Go updates (`gomod`).
3. It keeps its own docs: its ADRs in `services/cron-service/docs/adr/`, its progress in
   `services/cron-service/docs/progress/` and its spec in `services/cron-service/SPEC.md`. Decisions that stay inside it
   go there; this ADR stays at the root because adding a service changes the whole repository.

**Alternatives considered:**
- **Scheduled jobs inside the Python project.** One language and one CI job set, but the jobs would share the root
  project's release and dependencies, and the trial wouldn't exercise a Go service.
- **GitHub Actions `schedule` workflows.** Nothing to run or deploy, but jobs would be limited to what a runner can do on
  a timer, with no state of their own.

## Enforced Invariants

None yet. Once the service schedules something real, propose a SeamSpec rule for that behaviour, tested from outside
(build the binary and check what it does), since this repository's SeamSpec runs pytest only.

## Consequences

- The repository has two toolchains, Python and Go: contributors and agents need Go, gofmt and golangci-lint for the
  service, as `AGENTS.md` lists.
- Every pull request runs the service's jobs as well as the root's, whichever folder it changes.
- What the service schedules, and how (in-process timer, system cron, a platform's scheduled job), is open: each gets an
  ADR in the service's own folder, and its spec says what it does.
