# services/cron-service · Specification

What services/cron-service does and is for. Decisions and the reasons behind them are in the ADRs, what each change did is in the progress entries; this file says what the project is meant to do. A change to behaviour, CLI flags, APIs or configuration updates it in the same pull request.

## Purpose

To run swerepo-test's scheduled jobs on their own, apart from the Python project at the root (ADR-20261208-4de5). Today it is a starting scaffold: it schedules nothing yet.

## Who it's for

The people and agents building swerepo-test, who need jobs to run on a schedule.

## Behaviours

- Run with `go run .` (or its built binary), it prints `Hello from cron-service!` and exits with status 0. It takes no flags or configuration.

## Out of scope

- Scheduling and running jobs: not built yet.

## Open questions

- Which jobs it runs, and how often.
- How it is scheduled: its own timer as a long-running process, the system's cron, or a platform's scheduled jobs.
- How it is deployed and configured.
