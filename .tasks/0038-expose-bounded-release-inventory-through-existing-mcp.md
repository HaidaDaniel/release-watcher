# Task 0038 - Expose bounded release inventory through existing MCP

State: review
Owner: codex-uml-w1-rw38
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0037
Tags: uml,w1,p0

## Goal

Add read-only list_release_inventory bound to watch and generation. Keyset page at most 100 including stable IDs, labels, ordering, removed flag and certainty. Reject mixed cursors.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/mcp/tools.go
- docs/media-core-w0.md

## Files allowed to edit

- internal/store/release.go
- internal/app/catalog.go
- internal/app/dto.go
- internal/mcp/tools.go
- tests/app/*.go
- tests/mcp/*.go
- tests/store/*.go
- .tasks/0038-expose-bounded-release-inventory-through-existing-mcp.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/mcp/tools.go at registerTools. Show truncates at 200 so a silent baseline cannot drive a whole book.
2. Add read-only list_release_inventory bound to watch and generation. Keyset page at most 100 including stable IDs, labels, ordering, removed flag and certainty. Reject mixed cursors.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- 211 items traverse 100+100+11 without loss
- Wrong watch and changed generation fail explicitly
- Old list_events clients unaffected
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; keep event v1.0 and isolated RW storage

## Required evidence

- Candidate SHA and sanitized proof for 211 items traverse 100+100+11 without loss / wrong watch and changed generation fail explicitly / old list_events clients unaffected

## Review questions

- Does the change resolve this observable gap? Show truncates at 200 so a silent baseline cannot drive a whole book.

## Counterexample searches

- 211 items traverse 100+100+11 without loss / wrong watch and changed generation fail explicitly / old list_events clients unaffected

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/mcp ./tests/app ./tests/store","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add read-only list_release_inventory bound to watch and generation. Keyset page at most 100 including stable IDs, labels, ordering, removed flag and certainty. Reject mixed cursors. Verify 211 items traverse 100+100+11 without loss, wrong watch and changed generation fail explicitly, old list_events clients unaffected. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record rcatalog outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · release-watcher · P0 · complexity complex · lane D, Go watcher and SDK.
- Context: ADR-0018 and ADR-0026/27. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/release.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
