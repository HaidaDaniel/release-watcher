# Task 0034 - Document supervised APK handoff for release-watcher

State: doing
Owner: opencode-supervised
Mode: mvp
Lane: implementation
Scope: docs
Risk: low
Parallel: false
Depends on: 0033
Tags: docs,apk,INTERACTIVE

## Goal

Give a maintainer of release-watcher a local checklist for choosing one APK card and confirming a visible supervised handoff before work starts.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- package.json
- scripts/verify-push.sh

## Files allowed to edit

- docs/task-system.md

## Files forbidden to edit

- src/**
- internal/**
- cmd/**
- web/**
- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Keep NAS services and the MCP endpoint unchanged. Explain that normal publication still requires scripts/verify-push.sh and never grants deployment authority.
2. Add a concise Supervised handoff section for release-watcher in docs/task-system.md. Identify the approved APK build 0.6.6 at 773b69a and require a clean checkout matching origin/main and the live branch.
3. Explain that the coordinator chooses a todo card with Owner none and the exact INTERACTIVE tag. Require low or medium risk plus completed dependencies and exact editable files without globs or task metadata.
4. Include the literal helper subcommand agents plan release-watcher PREVIOUS_OPERATION --task NNNN. Explain how to replace NNNN and use the last CLOSED operation from agents --json. Omit PREVIOUS_OPERATION only for an unused slot.
5. Explain READY as read-only preflight. Describe a separate explicit order from coordinator chat and confirm the worker appears in its own tab in the named Herdr space release-watcher. Stop on a refusal or missing visible worker. Never start a hidden fallback.

## Acceptance criteria

- Use the actual project ID and branch and include the helper syntax exactly
- Keep the host workflow and existing headings intact
- Explain that READY cannot prove launch or authorize publication
- Describe a visible worker and a safe stop on refusal
- Include the project-specific constraint about scripts/verify-push.sh

## Invariants

- Documentation only
- No deployment or data access
- Preserve unrelated sections

## Review questions

- Can a user distinguish a successful plan from a running worker and from a verified result?

## Counterexample searches

- A tag is missing or a path is a glob
- The wrong branch or an unanchored space is selected
- An old CLI prints the same version

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq 'agents plan release-watcher PREVIOUS_OPERATION --task NNNN' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"handoff","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq 'origin/main' docs/task-system.md && grep -Fq 'INTERACTIVE' docs/task-system.md && grep -Fq 'Herdr' docs/task-system.md && grep -Fq 'READY' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"project","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq '773b69a' docs/task-system.md && grep -Fq 'scripts/verify-push.sh' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"whitespace","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"git diff --check HEAD~1 HEAD","evidenceRef":"docs/task-system.md"}`

## Documentation updates

- Update docs/task-system.md with a concise operator checklist
- The integration owner records lifecycle progress in docs/progress.md

## Notes

- The worker edits documentation only. Do not run commands or change Git. The coordinator runs the checks on the candidate and none is claimed to pass today.
