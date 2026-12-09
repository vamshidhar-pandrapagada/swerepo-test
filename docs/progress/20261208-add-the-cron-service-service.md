# 2026-12-08 · Add the cron-service service

**Branch:** `add-service-cron-service`

## Done

- Started `services/cron-service`, a Go module, with `swerepo add service cron-service --lang go`: a scaffold that prints a greeting, and its first test.
- CI runs its own `lint-services-cron-service` and `test-services-cron-service` jobs, and `ci-ok` waits for them; the root's pytest leaves its folder out.
- Dependabot proposes the service's Go updates (`gomod`); `AGENTS.md` and the runbooks list its commands.
- The service keeps its own ADRs, progress and spec (`services/cron-service/SPEC.md` says what the scaffold does today).
- ADR-20261208-4de5 records the decision. No SeamSpec rules locked.

## Next

- Decide what the service schedules and how, each in an ADR in `services/cron-service/docs/adr/`, then replace the scaffold.
- Propose a SeamSpec rule for that behaviour once it exists.
