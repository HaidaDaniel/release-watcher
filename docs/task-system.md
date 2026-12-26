# Task System

- One task file per unit of work.
- Each task must list context files, allowed files, acceptance criteria, and verification commands.
- Choose checks from this repository's tools and the task's changed behavior; APK does not impose its own quality pipeline.
- Use focused feedback during edits and a non-overlapping final verification set on the committed candidate; coverage already runs its measured tests.
- Documentation-only tasks need applicable contract, link, or example checks rather than unrelated application suites.
- Independent review inspects current trusted evidence and focused counterexamples; rerun broader checks when evidence is stale, failed, missing, or insufficient.

- Pre-push verification is mandatory in normal development: missing pnpm/APK is an error, not a silent skip. Secret scanning covers staged additions and never prints matched values.

## Supervised handoff for release-watcher

Local checklist for handing one card to a visible supervised worker. Leave NAS services and the MCP endpoint unchanged. Normal publication still requires `scripts/verify-push.sh` and never grants deployment authority.

1. Confirm the baseline. Use the approved APK build `0.6.6` pinned at `773b69aee32ba1882299dcc8db797da3dbfa6eaa` (`773b69a`); a `0.6.6` version banner alone cannot identify that build. Confirm the source, tarball integrity and installed CLI, and start from a clean checkout whose HEAD matches `origin/main` and the live branch. Stop on a wrong branch or an unanchored space selection.
2. Choose one card. The coordinator selects a `todo` card with `Owner: none` and the exact `INTERACTIVE` tag. Require low or medium risk, completed dependencies, and exact editable files with no globs and no task metadata. Stop if the tag is missing or a path is a glob.
3. Plan read-only. Run `agents plan release-watcher PREVIOUS_OPERATION --task NNNN`. Replace `NNNN` with the 4-digit card number and `PREVIOUS_OPERATION` with the last CLOSED operation id from `agents --json`; omit `PREVIOUS_OPERATION` only for an unused slot. `READY` is read-only preflight: it cannot prove a worker launched and does not authorize publication.
4. Start visibly. Launch only on a separate explicit order from the coordinator chat, then confirm the worker appears in its own tab in the Herdr space named `release-watcher`. Stop on a refusal or a missing visible worker; never start a hidden fallback. Keep `READY`, a running visible worker and a verified result distinct.
