# Release Watcher provider examples, v1

These synthetic examples were captured with the Go MCP SDK on loopback.
The `request` object contains tool arguments. The `result` object retains
`isError` and `structuredContent`. An error is never an empty success.
The CLI example uses the original CLI envelope. No live source is needed.

| Files | Tool or command | Expected consumer behaviour |
| --- | --- | --- |
| add, duplicate-add | add_watch | Bind the watch and publication once. A repeat keeps both IDs. |
| inventory-partial | list_release_inventory | One observed chapter of 211 cannot establish a complete baseline. |
| recovered-baseline | scan_watch | Generation g2 completes the catalogue without a release event. |
| events-empty | list_events | Preserve the prior checkpoint if the page is empty. |
| inventory-page1 through inventory-page3 | list_release_inventory | Read 100, 100 and 11 items in order with a consistent binding, generation and observation time. Stop at the empty cursor. |
| inventory-stale | list_release_inventory | Restart paging after a generation change. |
| events-added, events-changed, events-removed, events-reappeared | list_events | Track N1234A/212 through addition, edit, removal and return. |
| events-duplicate | list_events | Replay of events-changed after a server restart. Deduplicate by event ID. |
| bad-after | list_events | Unknown event cursor. Stop side effects and reconcile. |
| events-mcp, events-cli | list_events and events --json | The CLI data object equals the SDK structured content with the same four event IDs. |
| events-legacy-count | list_events | A separate upgraded schema 3 fixture preserves a v1.0 count-only event. Do not infer a chapter ID from its count. |

Producer IDs, opaque cursors, observation instants and dedupe keys have
stable synthetic values. The fixture origin in chapter links is replaced
with the public URL spelling. Treat all URLs and cursors as example data.
The test compares actual SDK responses before normalizing restart replays,
and compares CLI data against the SDK response before substitution.

Run `go test -count=1 -run '^Test(WatcherProtocolRoundTrip|LegacyV1EventAcrossUpgrade)$' ./tests/mcp`
at the repository root. To regenerate intentionally, append
`-args -update-watcher-fixtures` and review the JSON diff before updating
`SHA256SUMS` with `LC_ALL=C sha256sum *.json > SHA256SUMS` here.
Validate this set with `sha256sum -c SHA256SUMS`.
