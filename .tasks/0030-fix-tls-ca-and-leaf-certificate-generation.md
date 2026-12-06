# Task 0030 - Fix TLS CA and leaf certificate generation

State: doing
Owner: opencode-primary-hy4
Mode: mvp
Lane: implementation
Type: bugfix
Scope: tls,pki,deployment,security,scripts,docs
Risk: high
Parallel: false
Depends on: none
Tags: tls,pki,security,hermes,bugfix

## Goal

Restore strict TLS/PKI compatibility for Hermes by providing a repository-owned CA/leaf generator with correct Basic Constraints, Key Usage, SKI/AKI, SAN, KU and EKU.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/deployment.md
- docs/decisions.md
- deploy/hermes/README.md
- deploy/hermes/nginx-mcp.conf.example

## Files allowed to edit

- scripts/**
- tests/tls/**
- deploy/hermes/**
- docs/**
- .tasks/**
- tmp/apk/0030/**

## Files forbidden to edit

- cmd/**
- internal/**
- migrations/**
- go.mod
- go.sum

## Steps

1. Confirm root cause from scratch artifacts and strict validation.
2. Add the generator script and CA/leaf configs with critical CA Basic Constraints, critical CA Key Usage (keyCertSign and cRLSign), SKI and AKI.
3. Preserve leaf SAN, Key Usage and EKU; add strict verification and document usage.

## Acceptance criteria

- Generated CA has critical Basic Constraints CA:TRUE and critical Key Usage keyCertSign and cRLSign.
- CA SKI/AKI are present; leaf keeps correct SAN, Key Usage and EKU; no secrets are committed; application behavior is unchanged.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- No TLS verification weakening; no VERIFY_X509_STRICT downgrade; no private keys in Git; no MCP API/DB/architecture change

## Required evidence

- Pre-fix failing signal or captured best-effort observation with environment and limits, plus the post-fix result and regression output where practical.

## Review questions

- Was a failing signal attempted before the fix, and are hypotheses distinguished from proven root cause?
- Does the fix address the root cause rather than only the symptom?

## Counterexample searches

- Search a UI-only defect, an intermittent race, an inaccessible provider, a host without a test framework, and an expensive reproducer.
- Search adjacent inputs, error paths, and repeated execution.

## Verification

- `{"id":"strict-x509","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"bash tests/tls/migration-scenarios.sh && go test ./tests/tls/...","evidenceRef":"local strict X.509 verification and migration scenarios run"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"push-checks","type":"automated","required":true,"environment":"local","profile":"report","command":"scripts/verify-push.sh","evidenceRef":"local scripts/verify-push.sh run"}`

## Documentation updates

- docs/deployment.md
- docs/decisions.md
- docs/progress.md

## Notes

- Keep the fix narrow. Reproduction is best-effort, not a forced completion gate.
- Select runnable host-repository checks with --verification-json; template shell commands are examples. Prefer focused feedback and a non-overlapping final set; do not repeat a suite through test, coverage, quality, and release aggregates. Report checks must execute the relevant tests and produce the declared artifact in one host command. Preserve required domain evidence.
