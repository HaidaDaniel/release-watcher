# Task 0031 - Add strict X.509 regression tests for TLS chain

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: test
Scope: tls,pki,testing,security
Risk: medium
Parallel: false
Depends on: 0030
Tags: tls,pki,tests,security

## Goal

Add regression tests that fail on the original CA defect using strict OpenSSL and Python verification, covering full chain AKI/SKI, issuer, serial, SAN, KU and EKU.

## Context files

- AGENTS.md
- docs/task-system.md
- .tasks/0030-fix-tls-ca-and-leaf-certificate-generation.md

## Files allowed to edit

- tests/**
- scripts/**
- .tasks/**
- tmp/apk/0031/**

## Files forbidden to edit

- cmd/**
- internal/**
- migrations/**
- go.mod
- go.sum

## Steps

1. Create strict verification script; add negative fixture with CA missing Key Usage; assert critical CA flags and keyCertSign/cRLSign; verify AKI/SKI chain match
2. issuer and serial; add Python 3.13+ strict verification when available

## Acceptance criteria

- Original CA fixture fails; fixed CA passes; tests check AKI/SKI
- issuer
- serial
- SAN
- KU
- EKU; tests run locally and integrate with verify-push

## Invariants

- No TLS verification weakening; no private keys committed; no business logic changes

## Verification

- `{"id":"tls-regression","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test ./tests/tls/... && bash tests/tls/verify-strict.sh","evidenceRef":"local TLS regression run"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`

## Documentation updates

- docs/progress.md

## Notes

- Prefer focused regression tests.
- Select runnable host-repository checks with --verification-json; template shell commands are examples. Prefer focused feedback and a non-overlapping final set; do not repeat a suite through test, coverage, quality, and release aggregates. Report checks must execute the relevant tests and produce the declared artifact in one host command. Preserve required domain evidence.
