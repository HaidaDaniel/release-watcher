# Task 0041 - Qualify watcher upgrade and private MCP on NAS

State: review
Owner: codex-rw-nas
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0040,0039
Tags: uml,w1,p0

## Goal

After operator authorization inventory private state without opening with a new binary. Quiesce timer and clients. Take supported backup, rehearse on an isolated copy, then qualify matched upgrade and restricted loopback MCP. Keep unauthorized source access disabled.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/store/store.go
- docs/media-core-w0.md

## Files allowed to edit

- docs/uml-watcher-rollout.md
- .tasks/0041-qualify-watcher-upgrade-and-private-mcp-on-nas.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- internal/**
- web/**
- cmd/**

## Steps

1. Read internal/store/store.go at Open. A new binary can migrate the existing watcher on open. No current MCP capabilities have been observed on NAS.
2. After operator authorization inventory private state without opening with a new binary. Quiesce timer and clients. Take supported backup, rehearse on an isolated copy, then qualify matched upgrade and restricted loopback MCP. Keep unauthorized source access disabled.
3. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- verify old watches and events survive plus CLI read and SDK capability checks
- no TLS trust changes or external calls
- Restore previous pair on any mismatch
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for verify old watches and events survive plus CLI read and SDK capability checks / no TLS trust changes or external calls / restore previous pair on any mismatch

## Review questions

- Does the change resolve this observable gap? A new binary can migrate the existing watcher on open. No current MCP capabilities have been observed on NAS.

## Counterexample searches

- verify old watches and events survive plus CLI read and SDK capability checks / no TLS trust changes or external calls / restore previous pair on any mismatch

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/uml-watcher-rollout.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/uml-watcher-rollout.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. After operator authorization inventory private state without opening with a new binary. Quiesce timer and clients. Take supported backup, rehearse on an isolated copy, then qualify matched upgrade and restricted loopback MCP. Keep unauthorized source access disabled. Verify verify old watches and events survive plus CLI read and SDK capability checks, no TLS trust changes or external calls, restore previous pair on any mismatch. Record versions, observed outcomes and limitations.","evidenceRef":"docs/uml-watcher-rollout.md"}`

## Documentation updates

- Record rnas outcomes, command results, versions and outstanding limitations in docs/uml-watcher-rollout.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: media-core:0111. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/uml-watcher-rollout.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
