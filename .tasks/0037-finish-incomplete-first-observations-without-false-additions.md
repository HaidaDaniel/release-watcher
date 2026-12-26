# Task 0037 - Finish incomplete first observations without false additions

State: review
Owner: codex-uml-w1-rw37
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0036
Tags: uml,w1,p0

## Goal

Distinguish first trusted inventory from later diffs. Suppress additions and removals until a full baseline. Preserve previously trusted releases through count-only fallback and report uncertainty.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/scan.go
- docs/media-core-w0.md

## Files allowed to edit

- internal/scan/scan.go
- internal/app/add.go
- internal/app/scan.go
- tests/app/*.go
- tests/scan/*.go
- .tasks/0037-finish-incomplete-first-observations-without-false-additions.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/scan.go at applyBaseline. W0 replay of a partial first catalog produced 210 old releases as new.
2. Distinguish first trusted inventory from later diffs. Suppress additions and removals until a full baseline. Preserve previously trusted releases through count-only fallback and report uncertainty.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- 1 of 211 then 211 emits zero
- 212 emits only the new ID once
- Count-only and truncated pages cannot erase releases
- Restored tombstone retains history
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for 1 of 211 then 211 emits zero / 212 emits only the new ID once / count-only and truncated pages cannot erase releases / restored tombstone retains history

## Review questions

- Does the change resolve this observable gap? W0 replay of a partial first catalog produced 210 old releases as new.

## Counterexample searches

- 1 of 211 then 211 emits zero / 212 emits only the new ID once / count-only and truncated pages cannot erase releases / restored tombstone retains history

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/scan ./tests/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Distinguish first trusted inventory from later diffs. Suppress additions and removals until a full baseline. Preserve previously trusted releases through count-only fallback and report uncertainty. Verify 1 of 211 then 211 emits zero, 212 emits only the new ID once, count-only and truncated pages cannot erase releases, restored tombstone retains history. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record rsilent outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity medium · lane D, Go watcher and SDK.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/scan/scan.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
