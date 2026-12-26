# Task 0035 - Guard source access before any catalog request

State: review
Owner: codex-uml-w1-rw35
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0016
Tags: uml,w1,p0

## Goal

Separate API metadata approval from catalogue permission. Fail closed for unapproved live access on add and scan including redirects. Retain local injected test endpoints and permitted RSS.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/source/naro.go
- docs/media-core-w0.md

## Files allowed to edit

- tests/cli/*.go
- internal/cli/cli.go
- internal/source/naro.go
- internal/source/source.go
- internal/source/feed.go
- internal/source/httpx/*.go
- internal/config/*.go
- tests/source/*.go
- .tasks/0035-guard-source-access-before-any-catalog-request.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/source/naro.go at (*NaroAdapter).Fetch. The adapter reads HTML on add even if only metadata was expected. Users need a compliant refusal before any request.
2. Separate API metadata approval from catalogue permission. Fail closed for unapproved live access on add and scan including redirects. Retain local injected test endpoints and permitted RSS.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Prove CLI config reaches the adapter and a denied watch makes zero requests through both add and scan.
- Policy denied makes zero outbound calls
- Approved fixture remains usable
- Revocation before a scheduled scan preserves the old inventory without removal
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for policy denied makes zero outbound calls / approved fixture remains usable / revocation before a scheduled scan preserves the old inventory without removal

## Review questions

- Does the change resolve this observable gap? The adapter reads HTML on add even if only metadata was expected. Users need a compliant refusal before any request.

## Counterexample searches

- policy denied makes zero outbound calls / approved fixture remains usable / revocation before a scheduled scan preserves the old inventory without removal

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/source ./internal/source/httpx ./tests/cli","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record rguard outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity complex · lane D, Go watcher and SDK.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/source/naro.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
