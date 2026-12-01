# Task 0029 - Upgrade AgenticProjectKit to v0.6.3

State: done
Owner: opencode-unified-20261201
Mode: maintenance
Lane: maintenance
Scope: tooling,dependencies,docs,workflow
Risk: medium
Parallel: false
Depends on: none
Tags: tooling,apk,upgrade,dependencies

## Goal

Upgrade development tooling to the immutable AgenticProjectKit v0.6.3 tag without changing runtime or release behavior, following the canonical agent-driven upgrade workflow.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/progress.md
- package.json
- pnpm-lock.yaml

## Files allowed to edit

- package.json
- pnpm-lock.yaml
- AGENTS.md
- CLAUDE.md
- GEMINI.md
- .gitignore
- docs/progress.md
- docs/decisions.md
- .tasks/0029-upgrade-agenticprojectkit-to-v063.md

## Files forbidden to edit

- cmd/**
- internal/**
- migrations/**
- deploy/**
- scripts/**
- go.mod
- go.sum
- .github/workflows/**
- release/**

## Steps

1. Inspect declared pin, lock resolution, installed executable and config schema; stop on identity disagreement.
2. Read the v0.6.3 release note and upgrade section; record the annotated tag object and peeled commit.
3. Pin v0.6.3 with pnpm and regenerate the lockfile; verify the installed `apk --version` is 0.6.3.
4. Run `apk adopt --preview`, apply only reviewed bounded changes, and sync generated instructions intentionally.
5. Run `apk doctor`, `apk lint --json`, `apk sync`, `apk status` and the host `scripts/verify-push.sh` checks.
6. Inspect the final diff; confirm no runtime, deploy, migration or release file changed and no task evidence was reset.

## Acceptance criteria

- package.json and pnpm-lock.yaml resolve the exact v0.6.3 tag commit; installed `apk --version` is 0.6.3.
- No runtime, migration, deploy, module or release file changes.
- `apk lint`, `doctor`, `sync`, `status` pass; Go build/vet/test pass.
- Existing tasks and evidence are not reopened, reset or rebound.

## Invariants

- The upgrade is tooling only; application behavior is unchanged.
- Generated instructions change only through APK ownership primitives.
- No existing task baseline, candidate or evidence is rewritten.

## Review questions

- Do declared, locked and installed APK identities agree on v0.6.3?
- Did any runtime, migration, deploy or release file change?
- Were customized generated files preserved?
- Was any historical task evidence silently reset?

## Counterexample searches

- Diff `go.mod`, `go.sum`, `cmd/**`, `internal/**`, `migrations/**`, `deploy/**`, `scripts/**` and `release/**`; require no change.
- Run `pnpm install --frozen-lockfile` twice; require an unchanged lockfile.
- Re-read a done task's gate subject and evidence before and after; require equality.

## Verification

- `{"id":"go-suite","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./... && go test ./..."}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"apk-doctor","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"doctor"}`
- `{"id":"apk-sync","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"sync-check"}`
- `{"id":"apk-status","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"status"}`

## Documentation updates

- docs/progress.md: record the tooling upgrade when lifecycle changes.

## Notes

- Milestone: M0 tooling. No runtime or release change.
- Tests/commands above are made runnable by this task; none is claimed to pass until the candidate is verified.
