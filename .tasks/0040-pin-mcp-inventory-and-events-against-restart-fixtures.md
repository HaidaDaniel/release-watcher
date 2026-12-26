# Task 0040 - Pin MCP inventory and events against restart fixtures

State: review
Owner: codex-uml-w1-rw40
Mode: mvp
Lane: testing
Type: test
Scope: tests
Risk: medium
Parallel: true
Depends on: 0038,0035
Tags: uml,w1,p0

## Goal

Export sanitized golden structuredContent for add, recovered baseline, inventory pages, changed, removed, reappeared, duplicate and bad after. Test real SDK server restart on scratch DB.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- tests/mcp/mcp_test.go
- docs/media-core-w0.md

## Files allowed to edit

- tests/e2e/*.go
- tests/mcp/*.go
- tests/mcp/testdata/**
- .tasks/0040-pin-mcp-inventory-and-events-against-restart-fixtures.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read tests/mcp/mcp_test.go at TestMCPReadToolsAndMutations. Detached consumers need wire examples that separate a silent catalog from events.
2. Export sanitized golden structuredContent for add, recovered baseline, inventory pages, changed, removed, reappeared, duplicate and bad after. Test real SDK server restart on scratch DB.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- MCP reconnect recovers the same page or explicit stale
- CLI events and SDK agree on IDs
- No delivery during incomplete baseline
- Legacy v1 stays readable
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for MCP reconnect recovers the same page or explicit stale / CLI events and SDK agree on IDs / no delivery during incomplete baseline / legacy v1 stays readable

## Review questions

- Does the change resolve this observable gap? Detached consumers need wire examples that separate a silent catalog from events.

## Counterexample searches

- MCP reconnect recovers the same page or explicit stale / CLI events and SDK agree on IDs / no delivery during incomplete baseline / legacy v1 stays readable

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/mcp ./tests/e2e","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Export sanitized golden structuredContent for add, recovered baseline, inventory pages, changed, removed, reappeared, duplicate and bad after. Test real SDK server restart on scratch DB. Verify MCP reconnect recovers the same page or explicit stale, CLI events and SDK agree on IDs, no delivery during incomplete baseline, legacy v1 stays readable. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record rtest outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity medium · lane H, integration and fault injection.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/e2e/*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
