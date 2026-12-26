# Task 0036 - Persist source observation generation and completeness

State: review
Owner: codex-uml-w1-rw36
Mode: mvp
Lane: migration
Type: migration
Scope: internal,migrations,tests
Risk: high
Parallel: true
Depends on: 0017
Tags: uml,w1,p0

## Goal

Record monotone per publication generation, observed count, mode, completeness, warning and last good generation atomically with releases. Legacy state unknown until proven. Expose additive status.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/scan.go
- docs/media-core-w0.md

## Files allowed to edit

- tests/cli/cli_test.go
- migrations/0004_*.sql
- internal/store/source.go
- internal/store/publication.go
- internal/store/scanrun.go
- internal/store/store.go
- internal/domain/*.go
- internal/app/add.go
- internal/app/scan.go
- internal/app/show.go
- internal/app/dto.go
- tests/app/*.go
- tests/store/*.go
- .tasks/0036-persist-source-observation-generation-and-completeness.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/scan.go at scanOne. Show can retain the add warning after recovery. Consumers need trustworthy latest evidence.
2. Record monotone per publication generation, observed count, mode, completeness, warning and last good generation atomically with releases. Legacy state unknown until proven. Expose additive status.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Check previous schema three backups and update CLI schema reporting tests for the new ledger without weakening pin assertions.
- Partial 1 of 211 then full 211 across reopen changes generation and clears warning
- Concurrent read sees one snapshot
- Failed scan never upgrades trust
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for partial 1 of 211 then full 211 across reopen changes generation and clears warning / concurrent read sees one snapshot / failed scan never upgrades trust

## Review questions

- Does the change resolve this observable gap? Show can retain the add warning after recovery. Consumers need trustworthy latest evidence.

## Counterexample searches

- partial 1 of 211 then full 211 across reopen changes generation and clears warning / concurrent read sees one snapshot / failed scan never upgrades trust

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/app ./tests/store ./tests/cli","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Record monotone per publication generation, observed count, mode, completeness, warning and last good generation atomically with releases. Legacy state unknown until proven. Expose additive status. Verify partial 1 of 211 then full 211 across reopen changes generation and clears warning, concurrent read sees one snapshot, failed scan never upgrades trust. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record robs outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity complex · lane D, Go watcher and SDK.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to migrations/0004_*.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
