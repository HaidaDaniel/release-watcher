# Task 0039 - Allow a single watch scan through the MCP write gate

State: review
Owner: codex-uml-w1-rw39
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0035,0038
Tags: uml,w1,p0

## Goal

Expose scan_watch gated by authenticated write capability. One bound ID, active only, respect server deadline, scan lock and minimum cadence. Return partial and next permitted time.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/mcp/tools.go
- docs/media-core-w0.md

## Files allowed to edit

- internal/mcp/tools.go
- internal/mcp/server.go
- internal/app/scan.go
- tests/mcp/*.go
- tests/app/*.go
- .tasks/0039-allow-a-single-watch-scan-through-the-mcp-write-gate.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/mcp/tools.go at registerTools. CLI scan by ID exists but eight MCP tools do not expose it.
2. Expose scan_watch gated by authenticated write capability. One bound ID, active only, respect server deadline, scan lock and minimum cadence. Return partial and next permitted time.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- The provider needed for 0041 includes this capability. MC may keep the manual scan UI off until 0125.
- Read-only denial and paused watch cause no fetch
- Simultaneous requests yield at most one scan
- Timeout reconciles by status
- No scan-all option
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for read-only denial and paused watch cause no fetch / simultaneous requests yield at most one scan / timeout reconciles by status / no scan-all option

## Review questions

- Does the change resolve this observable gap? CLI scan by ID exists but eight MCP tools do not expose it.

## Counterexample searches

- read-only denial and paused watch cause no fetch / simultaneous requests yield at most one scan / timeout reconciles by status / no scan-all option

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/mcp ./tests/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Expose scan_watch gated by authenticated write capability. One bound ID, active only, respect server deadline, scan lock and minimum cadence. Return partial and next permitted time. Verify read-only denial and paused watch cause no fetch, simultaneous requests yield at most one scan, timeout reconciles by status, no scan-all option. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record rscan outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity medium · lane D, Go watcher and SDK.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/mcp/tools.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
