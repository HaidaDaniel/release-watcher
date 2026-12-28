# Progress

Status vocabulary: `planned`, `implemented`, `tested`, `deployed`, `blocked`. Documentation and task creation never imply implementation.

## Planned

- Whoosh Core deployment spike and first controlled deployment after MVP.
- Backlog sources and MCP stdio.

## Implemented

- APK v0.5.2 pinned as a dev dependency; repository initialized in `mvp` mode.
- Foundation documentation with explicit non-goals and honest status.
- Go CLI bootstrap with build identity (`version`, `help`, `doctor` skeleton).
- Lefthook pre-commit/pre-push configuration and local verification scripts; pre-push requires pnpm/APK lint and the secret scanner prints only file/line/type.
- Linux systemd service/timer skeletons.
- Build script for linux/amd64 and linux/arm64 with ldflags identity.
- Domain entities and SQLite schema version 3 with Work, Source, Publication, Watch, Release, Event, NotificationDelivery, ScanRun and Setting tables.
- Transactional repository layer with event/delivery dedupe and due-watch queries.
- SSRF-safe HTTP client with timeout, redirect limit, per-host pacing, retries, body limits and no environment proxy.
- Narō adapter using the official novel API plus paginated catalog pages, with complete/partial/count_only snapshots and the official `end` mapping (`0` completed/short story, `1` ongoing, unknown otherwise).
- RSS 2.0/RSS 1.0 and Atom adapter with stable entry ids and sliding-window semantics.
- Scan comparison with silent baselines, catalog add/update/remove, count-only change events, metadata/status events and event dedupe.
- CLI commands `add`, `list`, `show`, `scan`, `events`, `pause`, `resume`, `interval`, `remove` and `purge` with stable JSON, RU/EN human output and exit codes. `remove` preserves history; `purge` is the explicit destructive operation.
- Process-level scan lock and per-watch timeout/error isolation.
- Durable Telegram outbox with pending/sent/failed states, bounded retry/backoff, permanent-failure handling and dedupe.
- Grouped RU/EN event messages and `notify` command; events remain stored when Telegram is absent or failing.
- Single-file backup archive with manifest/hash and validated atomic restore.
- Read-only, schema-aware doctor without implicit migration.
- User-level install script and systemd service/timer installation path with a daily persistent timer, XDG rendering and explicit lingering guidance.
- Linux amd64 and arm64 builds; static systemd verification and local binary smoke checks.
- System-level NAS units with cgroup limits, dev-side release packaging/manifest, install/rollback and backup-prune helpers are installed on the NAS. The installer stages and verifies before switching current and rolls back previous current/units on failure; doctor detects system timers first and still supports user timers.
- A transient user-level smoke on the NAS (no installation, no timer) ran the release artifact against live Narō: baseline 210 chapters, zero false events, one unchanged scan, backup schema 3, cgroup peak ~11.6 MiB, ~0.35–0.63 s CPU across runs, zero OOM. This is smoke evidence, not a deployment.
- Whoosh Core was assessed at commit `24d8dc398e2d7baacf13338e44197ba0d471dde3`; its Git-build model does not support the required prebuilt-artifact flow without fighting the tool.
- Narō `end` mapping corrected to the official specification; unwatch preserves history and `purge` is explicit; daily persistent timer and doctor cadence check; non-leaking secret scanner and mandatory APK lint.
- Calendar-aware day scheduling prevents daily timer jitter/DST from skipping a day while preserving 6h/12h/24h/48h intervals.
- Streamable HTTP MCP server over `app.Service` with read-only and mutation tools, Bearer token auth and server-side write-mode gating is implemented.
- Separate MCP systemd unit with cgroup limits, a root-owned `mcp.env` token file and install/rotation helper is implemented and statically verified; it is not installed yet.
- `remove` cancels that watch's pending/failed deliveries atomically; canceled deliveries never send after restart or re-add, while pause does not cancel.
- Live Narō smoke and isolated E2E regression are implemented and pass.
- Media Core documentation is complete in its separate repository (docs only).
- System installer bootstraps the MCP token on first install and enables/starts `release-watcher-mcp.service` on every deployment; the scanner timer remains manual. The live NAS still needs a redeploy. Task 0028.

## Tested

- Foundation CLI JSON, help localization and build identity tests: see task 0002 evidence.
- Store tests: migrations idempotent, restart persistence, rollback, due-watch selection, event/delivery dedupe, release baseline/removal, transactional observation deletion (including shared Work/Source retention), invalid-enum rejection, unknown-cursor rejection, concurrent first-open migration locking and settings: see task 0003 evidence.
- `scripts/verify-push.sh` runs gofmt, secret scan, `go test ./...`, `go vet ./...`, `go build ./...` and APK lint, and fails clearly when pnpm is missing. Secret-scanner tests prove the matched value never reaches stdout/stderr.
- Narō status tests cover `end=0`, `end=1`, `null`, missing and unsupported values, plus `ongoing -> completed -> ongoing` transitions: see task 0011 evidence.
- Source tests: SSRF address policy (including exotic IPv6) and dial-time blocking, retry, pacing, header/body timeout, cancellation, redirect/body limits, status mapping, Narō catalog/pagination/partial/count-only/status-unknown/undercount/missing-update-block/empty-first-page/404-page-boundary, RSS 2.0/RSS 1.0/Atom parsing, relative links, fallback-id collisions and kind mismatch: see task 0004 evidence.
- A polite live Narō smoke against `N2166FE` records the actual API/catalog response: title `夢見る男子は現実主義者`, `ncode:N2166FE`, status `ongoing` (`end=1`), 210 baseline chapters, more than one catalog page and parsed publication dates; the baseline emitted no events. See task 0015 evidence.
- Isolated E2E covers 210→212 chapters, one grouped RU Telegram message (`+2`), replay dedupe, Telegram failure, restart/redelivery with no due watches, two-watch isolation and JSON output at each CLI stage: see task 0015 evidence.
- Notification tests: grouped RU/EN messages and grammar, dedupe, failure then retry, 429 retry_after, non-JSON 5xx/429 retries, permanent 403/400 not retried, max-attempt exhaustion, invalid responses, failed-delivery restart persistence, no configured Telegram, token not leaked in errors/stored last_error, `scan --no-notify` pending counts, `notify` JSON and automatic delivery: see task 0006 evidence.
- Application/scan/CLI tests: first add baseline without events, duplicate add (including offline), one/many new chapters, replay without duplicates, failure/recovery, empty and sliding RSS windows, count-only reconciliation (including previously removed releases), repeated status transitions, due/global intervals, pause/resume/remove, restart, recent-event history and pagination, metadata/status payloads, invalid/unknown URLs, concurrent scan lock, partial scan isolation and JSON CLI flows: see task 0005 evidence. Unwatch history preservation, re-add restoration and explicit purge: see task 0014 evidence.
- Installation tests: daily timer cadence, timer drop-ins and calendar-step parsing, doctor schedule warning, and lingering guidance: see task 0013 evidence.
- Installation tests: backup/restore round-trip, force/exclusivity, bad/missing manifest hash or size, newer/empty schema, sidecar cleanup, symlink/hardlink backup-target rejection, database/archive permissions, doctor schema/newer-schema/read-only sidecar behavior, systemd verification, install rendering with XDG/special paths: see task 0007 evidence.
- Linux amd64/arm64 builds and local binary smoke checks are recorded in docs/deployment.md.
- MVP acceptance matrix: `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `scripts/verify-push.sh`, `pnpm exec apkit lint`, linux/amd64 and linux/arm64 builds, release build identity, backup/restore with real data, doctor schema check, systemd unit validation, live Narō smoke, isolated E2E and JSON stdout purity.
- MCP wire-level tests cover initialize, tools/list, read tools, mutations, duplicate add, pagination, read-only rejection, auth/origin/host rejection, oversized body, invalid schemas, unknown/forbidden tools, SSRF, lock propagation, restart persistence and cancellation: see tasks 0024/0025 evidence.
- Notification cancellation tests cover pending, failed, sent, remove, re-add, restart, pause and shared watches: see task 0018 evidence.
- Scheduling regression tests cover day1 04:29 -> day2 04:18, evening add, missed days, 6h/12h/24h/48h, manual scan --all, same-window replay and Europe/Berlin DST transitions: see task 0017 evidence.
- NAS deployment acceptance: system-level install, effective cgroup limits (`cpu.max=40000 100000`, memory/swap/pids/io), SQLite persistence, service run, daily timer, backup/restore on a separate copy, upgrade from `1d89864` to `4d08eff` on a restored test DB and rollback on a separate test root: see task 0022 evidence.
- MCP deployment: `0.2.0`/`c7f996b` installed, loopback-only service active, effective cgroup limits and auth/tools verified; rollback `c7f996b`->`4d08eff` verified on a separate root. See task 0026 evidence and `deploy/hermes/README.md`.
- Signal/timeout/lock acceptance: a second concurrent scan exits 4 with a JSON `locked` error; SIGINT ends the scan with a partial-failure JSON envelope and exit 3; an external timeout terminates the process; a later run succeeds.
- Installer MCP autostart regression: the installer token bootstrap, enable command, their order, the root-owned `0600` mode and rollback of previous enable state are checked by `tests/install`: see task 0028 evidence.

## Deployed

- Release Watcher `0.2.0` at commit `c7f996b` is deployed system-level on a home NAS under the unprivileged `release-watcher` user. The daily scanner timer remains active; the new separate MCP service is active on `127.0.0.1:8741` with verified cgroup limits, read-only/write-mode checks and real SQLite reads. SQLite schema 3, verified backups, separate-copy restore and separate-root rollback passed. Telegram is not configured. Whoosh was not used.

## Blocked

- Hermes remote MCP acceptance: the NAS MCP service is deployed, LAN HTTPS is available at `https://<NAS_LAN_IP>:8742/mcp` with a self-signed CA, and the official Go MCP client negotiated `2026-07-28` over that route. Task 0026 remains blocked only on the operator installing the Hermes client and trusting the CA.
- Whoosh Core live deployment: no test host; assessment documented but not executed. Task 0008 remains blocked pending a real test host and explicit deployment permission.

## APK process note

Tasks 0003–0007 were recorded with `Depends on: none` even though their work was sequential. Their history and candidate-bound evidence are not rewritten. Corrective tasks 0011–0016 declare their real dependencies (`0007 -> 0011..0014 -> 0015 -> 0016 -> 0008`), and 0008 now depends on 0016. Some corrective tasks needed an append-only APK epoch because their claim baseline was captured after edits; the predecessor history remains visible and no old evidence was copied.

APK v0.5.2 typed 0016 as `release`, whose template asks for hosted CI, a tag and post-tag install evidence. 0016 actually accepted the functional MVP with local checks, a live Narō smoke and a report; no CI/tag/deploy was performed or claimed. The mismatch is recorded in ADR-0019. Future deployment work uses `Type: deployment` (0008) with real live checks; 0016 is not rewritten.

## Next step

Remaining backlog: redeploy on the NAS so MCP autostart takes effect (task 0028 repository fix is local only), Hermes remote MCP acceptance (task 0026), Whoosh Core deployment spike (task 0008), Whoosh vs ResLedger comparison (task 0009), and future sources/content delivery. Media Core documentation is complete in its separate repository. See docs/roadmap.md.

## TLS/PKI repair for Hermes (2026-12-06)

- Root cause confirmed from the original scratch artifacts: the CA at `tmp/mcp-tls/ca.crt` has `Basic Constraints critical CA:TRUE` and SKI/AKI, but no Key Usage extension; strict Python 3.14 validation therefore rejects it. The leaf already has correct SAN, Key Usage, EKU, SKI and AKI.
- Repository-owned CA/leaf configs, generator, strict verifier and migration script are implemented under `deploy/hermes/tls/`, `scripts/` and `tests/tls/`. Local strict validation, fresh-install, existing-install, idempotent re-run, rollback and mismatch scenarios pass. The existing leaf is preserved byte-for-byte, so no binary rebuild or application restart is needed; only Hermes CA trust must be updated.
- Regression tests cover the broken CA fixture, strict chain validation and all migration scenarios via `go test ./tests/tls/...`; tasks 0030 and 0031 are done with current independent review and APK gate pass.
- Live NAS backup/migration, Hermes trust update and the real MCP handshake remain blocked because no authorized SSH access to `192.168.0.94` or Hermes host was available. Task 0032 stays open with its live-evidence gate intentionally unsatisfied; see `deploy/hermes/TLS-RECOVERY.md`.
- Patch release preparation: candidate `933d1e728b31afb70dc303d364656e7a09894688` is published on `origin/main`. No binary source, MCP API, database or architecture changed, so no new Go binary version or tag is claimed; the patch is the TLS contract, generator, strict tests and recovery runbook. A binary patch version is not needed to deliver this fix and would falsely imply a rebuilt application.

## APK tooling upgrade 0.5.2 to 0.6.3 (2026-12-01)

- 0029 upgraded the development tooling pin to the immutable `v0.6.3` tag (annotated `7a10aa9`, peeled commit `aee63e91a1decd57598e376bfd94ba4fb7f21b55`); the lock resolves that exact codeload commit and `apk --version` reports `0.6.3`.
- `apk adopt --apply` added the two canonical bookkeeping ignore entries; `apk sync --write` updated generated `AGENTS.md` to the v0.6.3 wording while preserving project rules. `apk lint --json` reports zero findings and `apk doctor` passes.
- Go build, vet and tests pass unchanged. No runtime, migration, deploy or release file changed.

## 0033 · APK development tooling

The root lockfile selects the reviewed APK source `773b69a` for Supervised
tasks. Check a frozen install and the task verification record before
handoff. Project enrollment and permission to run a task remain separate.

## Unified Media Library W0

Registered W1 provider tasks 0035–0040 on the isolated planning branch. No execution, deployment or change to 0034. See [integration notes](media-core-w0.md).

0041 reserves the watcher-side operator rehearsal. It remains todo and requires separate deployment authority.

W0 priority review. 0039 is a prerequisite for the 0041 server candidate. The consumer UI for manual scan can follow later.

## 0035 · W1 source permissions

- Claimed on W0 `9087576` after 0016. Moved from doing to review on 2026-12-26. Local Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6 pinned to `773b69a`. Disposable SQLite and synthetic loopback servers only. Live smoke disabled.
- **Reproduction.** Before the fix, `go test -count=1 -run '^TestCLINaroPermissions$' ./tests/cli` failed. With API approved and catalog denied, add returned exit 0, created a watch and made two requests. The adapter fetched metadata unconditionally, then tried HTML. Even a catalog refusal could yield a successful count-only snapshot.
- **Policy.** A Narō watch needs both `RELEASE_WATCHER_NARO_API_APPROVED` and `RELEASE_WATCHER_NARO_CATALOG_APPROVED` true before the first request. Live defaults are closed. Grants cover only the built-in HTTPS pair or two injected loopback IP bases. With both options unset the latter remain usable for tests with private hosts enabled. A single grant or explicit denial blocks the watch. Invalid booleans fail configuration. The CLI loads policy on each invocation. Restart a running MCP service to reload its environment. Settings record operator decisions and confer no rights by themselves.
- **Focused checks passed.** The CLI regression now shows zero requests and no watch on failed adds. Approval produces two requests and one baseline row. Revoking the catalog before `scan --due`, then retrying by ID and with `--all`, yields zero requests, exit 3, unchanged releases and events, and a recorded failure. Restoring approval retains the same active release ID, clears the error and emits no events. The additive error code `source_policy_denied` identifies local refusals. HTTP 401/403 keep `source_forbidden`.
- **Redirect checks passed.** Narō rejects redirects from the API and every catalog page, including page two after 100 rows, without accepting a partial snapshot. RSS/Atom excludes `syosetu.com` and its subdomains at entry, redirect and before DNS after hostname normalization. Allowed RSS redirects, `TestCLIJSONNaroStages` and `TestMCPReadToolsAndMutations` passed locally. Event and CLI schemas remain v1.0. No deployment, NAS or live-source acceptance.
- **Review and fix.** Independent review requested changes on `8e67361`. The CLI regression reproduced four requests with two retries, a false `release.added` and exit 0 when metadata rose from one to two chapters and a catalog 403 body was truncated. An oversized 401 and a 302 with missing or malformed `Location` could also yield snapshots. The HTTP client now checks 401/403 before body reads and rejects exact-target 3xx before redirect parsing. Focused CLI, source, HTTP and reviewer fixture checks passed. The interrupted 403 now takes one API and one catalog request, exit 3, no retry, unchanged inventory and no event.
- **Done on 2026-12-26.** Reviewed candidate `f2233fe0d049ecce8d012b214ca02e135baa492c` on `codex/uml-w1-rw-0035`. APK task verify `verify-1798317470296-qxw0wm` passed scope and `go test -count=1 ./tests/source ./internal/source/httpx ./tests/cli`. Local Lefthook pre-push passed formatting, verify-fast, all Go packages, vet, build and APK lint. Lint reported the existing informational missing `docs/project-map.md` reference from 0027. The local Go wrapper cleared `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_COMMON_DIR` and `GIT_PREFIX` for nested Git tests. Repeat that isolation before a future push from a linked checkout. The standalone live smoke uses a default-denied registry.
- Fresh independent review by `codex-uml-w1-rw35-review2` passed on the same SHA (`evidence-1798317581041-5m866g`). A mixed scheduled scan additionally confirmed zero Narō requests after API revocation while permitted redirected RSS still ran. APK gate and done passed (`evidence-1798317601660-xjnghq`). Commit `861c48f` records only the task state. No push or merge.

## 0036 · Publication observations

- Doing on 2026-12-26 from `5d68d43` after 0017. Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6. Disposable SQLite and loopback fixtures only.
- Moved to review. Before the change, TestObservationRecovery reported a stale release_catalog_partial marker after a full scan. Add was the only writer of that source field. Schema 4 tracks the latest observation per publication and updates source fields and releases in one transaction. Show returns observation null for unproven legacy rows. A successful partial read advances generation but preserves the last complete generation. Show still limits release history to 200.
- Focused go test -count=1 -v -run 'TestObservation|TestSchemaThreeBackup' ./tests/app passed. A 1/211 baseline at generation 1 survived reopen and a forced release insertion failure. Retry persisted 211 at generation 2 with no stale warning. Count-only advanced to 3 with last good 2. Concurrent Show on a separate connection agreed with committed release counts through generation 12.
- A populated v3 archive restored with both rows. Interrupted ledger migration rolled back DDL and version. Two opens at v4 retained unknown status and a failed API scan kept it unknown. Rollback requires the previous binary and matching v3 backup. No live, NAS or consumer acceptance. Event reconciliation follows in 0037.
- Done on 2026-12-26. Candidate `fdff6cd7be1253b0807e21a7aa512f9a173f3368` passed file scope and `go test -count=1 ./tests/app ./tests/store ./tests/cli` (evidence-1798318307603-zm7xqh). The automated command reports the manual check as unavailable until recorded separately (evidence-1798318317629-gatw8c). Independent review by codex-uml-w1-rw36-review (evidence-1798318391089-24zfab) and APK gate passed on that SHA. Lifecycle commit `fbb2e6b35f07619a3a2a066bbb9be0a00a4e2163` only changes the task. Local branch only.

## 0037 · First complete catalogue

- Doing on 2026-12-26 from 9261bfb. Local Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6. Only synthetic loopback sources and disposable SQLite. No live, NAS or consumer deployment checks.
- Moved to review. TestFirstCompleteCatalogIsSilent reproduced a release.added for 210 historic IDs. The comparison treated a watch baseline in catalog mode as proof of completeness. The scan now checks the preceding observation in the write transaction. Narō observations with no proven catalogue build a silent baseline, including after a legacy upgrade. An incomplete page cannot remove rows or replace trusted identities. Count-only deltas after trust and silent count-only recovery follow the existing event v1 contract. Feed windows keep their existing behaviour.
- Focused go test on FirstComplete, UnknownCatalog, TrustedCatalog, PartialAfterFull, CountOnly and RSSSliding passed. A 1/211 add then full 211 stored 211 baseline rows with zero events and Telegram requests. Adding chapter 212 and repeating produced only N2166FE/212 once with one local notification. Count-only and truncated scans retained the original IDs, warnings and last good generation. Confirmed disappearance and reappearance preserved internal ID, first seen and history. Chapters arriving before the first complete observation are part of that baseline.
- Independent review requested changes on 740c586. Reproduced count_only 3 followed by a partial 1/3 being promoted prematurely. The new comparison bypassed the existing recovery guard. TestCountOnlyUntilFirstCompletePageSet and the independent regression now pass. Partial 1/3 and 2/3 preserve count_only and duplicate-add baseline 3. The observation records the partial rows seen. Full 3/3 switches to catalog silently.
- Fresh review on 5a3880c identified lost title and status events during 1/3 to 2/3 to full recovery. Reproduced both missing events despite updated stored metadata. Reconciliation now shares the transaction and outbox path with subsequent scans and suppresses only the baseline release diff. Focused tests including both reviewer scenarios passed. Changed title and ongoing to completed emitted one metadata and one status event, with zero release events during recovery or retry.
- Review on 5f48922 found that deferring visible additions after trust could permanently lose one across a following count-only response and silent recovery. Reproduced the zero-event sequence. Restored comparison of visible IDs on short pages after a complete baseline. Only a complete read can infer a removal. Focused mixed fallback and interrupted metadata outbox checks passed. Full 211, visible 212/213, count-only 213, full 213, replay emitted exactly one release.added for 212. The unobserved 213 joined silently on count-only recovery per v1.
- Done on 2026-12-26. Candidate d8a0dad3d457f776ef846e3e938d79d219201f4e passed file scope, go test -count=1 ./tests/scan ./tests/app and the separately recorded local observation (evidence-1798318921050-pqx8e2, evidence-1798318921937-z29dgl). Independent review by codex-uml-w1-rw37-review4 (evidence-1798319017500-bvuunf) and APK gate passed on that SHA. Lifecycle commit 865c2670e806296adfaf031ee6987cfe9ab4718f only changes the task. Local branch only.

## 0038 · Bounded MCP release inventory

- Doing on 2026-12-26 from d6864d3. Local Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6. Only synthetic loopback sources and disposable SQLite. No live, NAS or consumer deployment checks.
- Moved to review. Before the change TestInventoryDiscovery saw 200 of 211 releases with no inventory tool. Focused Inventory and MCPPagination tests now pass via the Go SDK v1.8.0 read-only server. The synthetic Narō result matches the proposed 0121 field names. All 211 external IDs, labels and numeric ordering survived 100 + 100 + 11 and retry. No source requests on reads. Removal preserves the final ID as a tombstone. List_events still returns one v1 event and a distinct event cursor.
- list_release_inventory takes watch_id and limit 1 through 100. Continue with after set to next_cursor and the same generation until next_cursor is empty. Inventory schema_version 1.0 includes total_count with tombstones, or at least the reported total when incomplete. Only a fully traversed complete generation proves absence. A 1/211 page remains incomplete. Legacy rows read as unknown with null observed_at. Unnumbered ties use immutable row ID. Each page uses a transaction and a keyset seek with a single lookahead row. Counting and sorting may scan the publication.
- Wrong watch, missing generation, corrupted or event cursors return invalid_cursor. Generation changes return stale_generation and require a restart. The checksum also binds the observation time. It cannot detect every database rollback. No consumer activation or bilateral certification.
- Done on 2026-12-26. Candidate 3e450f45d44035638fd13e4e5ef999d7e8140cdf passed file scope, go test -count=1 ./tests/mcp ./tests/app ./tests/store and the separately recorded local observation (evidence-1798319141898-kbj59v, evidence-1798319142456-5jxpny). Independent review by codex-uml-w1-rw38-review (evidence-1798319226706-0gjwe3) and APK gate passed on that SHA. Lifecycle commit c72fffbf1f8ff743189cb709870d26066c80256a only changes the task. Local branch only. The reviewer also traversed 17 + 74 + 20 + 100 across a server restart and rejected stale continuations after an unchanged scan.

## 0039 · Single-watch MCP scan

- Doing on 2026-12-26 from 7e7818c. Local Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6. Only synthetic loopback sources and disposable SQLite. No live, NAS or consumer deployment checks.
- Moved to review. Before the change TestScanWatchWriteGate failed because the write-enabled SDK server lacked scan_watch. The tool accepts only watch_id. It uses existing Bearer authentication, write registration and mutation limits. Manual checks may precede the calendar schedule. The configured system minimum of one minute since last check and the persisted failure delay apply across pause/resume and restart. This is a per-watch minimum, independent of the server token bucket. CLI scan by ID and daily scheduling are unchanged.
- Focused go test -race -count=1 -run TestScanWatch ./tests/mcp passed with Go SDK 1.8.0. Read-only, inactive, removed, unknown arguments, immediate retry and source permission denial made zero provider calls. One in-flight fetch excluded a second scan_watch and the scheduled scan. Pausing during the fetch discarded the result. A 300 ms server deadline canceled the loopback request, get_watch reported source_timeout with unchanged generation and events. Retry was rate limited. An incomplete scan returned partial, generation, last_success_at and next_allowed_at. The subsequent full check created one event.
- Treat tool errors or lost responses as uncertain until get_watch confirms status. scan_rate_limited returns the watch retry time. mcp_rate_limited reports the earliest server refill. Feed windows remain incomplete. Manual scans persist normal outbox entries without flushing unrelated deliveries. No automatic retries or scan-all input.
- Done on 2026-12-26. Candidate be29923492b6b6bd6b2b5d541573245a07aad207 passed file scope, go test -count=1 ./tests/mcp ./tests/app and the separately recorded local observation (evidence-1798319414355-exvk7r, evidence-1798319414983-4qv58g). Independent review by codex-uml-w1-rw39-review (evidence-1798319515832-zqtkcr) and APK gate passed on that SHA. Lifecycle commit 6e9fa51e1ddb79004c05752a658f2013ab7bcea4 only changes the task. Local branch only. Review additionally checked isolation of two due watches, exact retry boundary across restart and an expired request body.

## 0040 · MCP restart and event fixtures

- Doing on 2026-12-26 from 094b7cd. Local Linux amd64, Go 1.27.1, pnpm 12.29.0, APK 0.6.6. Only synthetic loopback sources and disposable SQLite. No live, NAS or consumer deployment checks.
- Moved to review. The initial TestWatcherProtocolRoundTrip failed on the missing add_watch structuredContent fixture. Captured 18 synthetic JSON examples under tests/mcp/testdata/release-watcher/v1 with MCP Go SDK v1.8.0. SHA256SUMS digest 2a6fab54ebe67a994adb3011a89453f74789eeaf9871146dd2ebe925a067db88. sha256sum -c passed. Identity substitutions, sample URLs, replay order and regeneration are documented beside the examples.
- Focused three-run replay and go test -race for TestWatcherProtocolRoundTrip and TestLegacyV1EventAcrossUpgrade passed. A real Streamable HTTP server and SQLite connection were closed and reopened on the same disposable database. The second inventory page and changed event replay matched before normalization. One visible chapter then all 211 produced no events, queued or sent messages. Chapter 212 generated add, update, removal and reappearance with four queued deliveries. Replays and duplicate add produced no duplicates. Stale inventory and unknown event cursors returned explicit tool errors.
- CLI events --json data and MCP list_events structuredContent agreed on every event and cursor before sanitization. A separate populated schema 3 fixture retained the original v1 count-only payload and unknown extension on upgrade. Restart uses new SDK and database instances in one test process. No real delivery, other repository edits or integrated consumer acceptance.
- Done on 2026-12-26. Candidate 92a26f25cfb574fa21109ce14e9accb61b89985c passed file scope, go test -count=1 ./tests/mcp ./tests/e2e and the separately recorded local observation (evidence-1798319727029-v86zbn, evidence-1798319727600-wyhs3p). Independent review by codex-uml-w1-rw40-review (evidence-1798319828474-9oik12) and APK gate passed on that SHA. Lifecycle commit 9c24e4300ee9e9bfe7adb81e4f755b7875f25d82 only changes the task. Local branch only. Local Lefthook pre-push passed gofmt, verify-fast, go test ./..., go vet ./..., go build ./... and APK lint using the W0 Git environment isolation. Lint still reports the informational missing docs/project-map.md reference from 0027. Read-only comparison with Media Core 0121 synthetic examples matched inventory request and response field sets, binding, totals and order for all 211 identities. This was a fixture comparison only.

0041 · In progress. The operator authorized the vdndisk window, Safe backups and a short isolated restore before upgrading to 78b0505 with rollback on error. Keep the original TLS trust, separate storage and private credentials. No external calls or downloader activation in these checks.

0041 · In review. The operator chose to keep existing write access and daily checks. [Live report](uml-watcher-rollout.md) records verified Safe recovery, schema 3 → 4 rehearsal, incompatible archive refusal, switch to 78b0505, SDK checks on both sides of a restart, all previous records retained and the original timer active.

0041 · Done. Verified the NAS deployment of 78b0505 on candidate `1028eb793eb545d1f38d1c4bc70cf80073a7e70c`. Automated and observed evidence, independent review, gate and pre-push verification passed.

```json
{"runId":"verify-1798448069075-3bm0dg","status":"done","role":"implement","commitIds":["1028eb7"],"diffId":"candidate:50c235829b1f0369a1dca9c9d5e8049dbeda0364ed1803cddf302d14a334c933","provenance":{"owner":"codex-rw-nas","reviewer":"codex-watch41-review-a","platform":"codex","model":"gpt-6"},"evidence":["evidence-1798448069230-t21l7h","evidence-1798448069784-33dyk3","evidence-1798448179317-xfq0jb"],"reviewFindings":[],"reason":"Real Watcher upgrade and recovery confirmed with no external source call."}
```
