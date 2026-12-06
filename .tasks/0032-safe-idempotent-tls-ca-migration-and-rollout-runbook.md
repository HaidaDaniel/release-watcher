# Task 0032 - Safe idempotent TLS CA migration and rollout runbook

State: blocked
Owner: none
Mode: mvp
Lane: implementation
Type: migration
Scope: tls,pki,migration,deployment,security,docs,runbook
Risk: critical
Parallel: false
Depends on: 0030,0031
Tags: tls,pki,migration,deployment,runbook,security

## Goal

Provide and locally validate an idempotent, backup-first CA reissue/migration that preserves the existing private key where possible, with rollback, fresh/existing/repeat scenarios and exact Hermes/NAS operator runbook; live execution requires operator access.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/deployment.md
- docs/decisions.md
- deploy/hermes/README.md
- .tasks/0030-fix-tls-ca-and-leaf-certificate-generation.md
- .tasks/0031-add-strict-x509-regression-tests-for-tls-chain.md

## Files allowed to edit

- scripts/**
- deploy/hermes/**
- docs/**
- .tasks/**
- tmp/apk/0032/**

## Files forbidden to edit

- cmd/**
- internal/**
- migrations/**
- go.mod
- go.sum

## Steps

1. Implement migration script with preflight
2. backup
3. key reuse
4. reissue
5. chain verify
6. idempotent re-run and rollback; validate fresh install
7. existing install
8. repeat migration and rollback locally; document NAS backup/migration and Hermes CA trust update; record MCP handshake verification procedure and cron coexistence check

## Acceptance criteria

- Migration is idempotent and rollback-safe; key preserved; full chain verified including AKI/SKI
- issuer and serial; leaf preservation assessed; local scenarios pass; runbook covers NAS backup
- Hermes CA update
- MCP handshake and cron check; live steps blocked pending operator access

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- No TLS verification weakening; no VERIFY_X509_STRICT downgrade; no Python downgrade; no private keys/tokens in Git; no unnecessary reinstall; no APK gate bypass

## Required evidence

- local migration scenario results.
- live NAS backup/migration record, Hermes CA trust update and real MCP handshake transcript. These require operator access to `192.168.0.94` and the Hermes host and are not available in this checkout; the task remains blocked until they are supplied.

## Review questions

- Does reissue preserve the leaf chain when possible? Is rollback complete on partial failure? Are live steps clearly blocked?

## Counterexample searches

- Interrupted migration
- repeated migration
- bad backup
- stale CA trust on Hermes
- leaf AKI mismatch after key reuse

## Verification

- `{"id":"migration-scenarios","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"bash tests/tls/migration-scenarios.sh","evidenceRef":"local migration scenarios run"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"push-checks","type":"automated","required":true,"environment":"local","profile":"report","command":"scripts/verify-push.sh","evidenceRef":"local scripts/verify-push.sh run"}`
- `{"id":"nas-live-migration","type":"manual","required":true,"environment":"live","profile":"trusted","instruction":"Back up and migrate the live TLS artifacts on 192.168.0.94, update Hermes CA trust, verify the real MCP handshake, tools list, a read-only call and the cron monitor; record the transcript.","evidenceRef":"NAS TLS migration and Hermes MCP handshake transcript"}`

## Documentation updates

- docs/deployment.md
- docs/decisions.md
- docs/progress.md
- deploy/hermes/README.md

## Notes

- Prefer reversible, idempotent steps.
- Select runnable host-repository checks with --verification-json; template shell commands are examples. Prefer focused feedback and a non-overlapping final set; do not repeat a suite through test, coverage, quality, and release aggregates. Report checks must execute the relevant tests and produce the declared artifact in one host command. Preserve required domain evidence.
- block: Local migration/runbook and all deterministic checks pass, but the required live check nas-live-migration cannot be executed: SSH password auth to NAS 192.168.0.94 is unavailable and no authorized Hermes host access was provided. Live TLS backup/migration, Hermes CA trust update, real MCP handshake and cron verification remain operator-owned. No evidence fabricated, no APK gate bypassed.
