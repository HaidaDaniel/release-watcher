package mcp_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HaidaDaniel/release-watcher/internal/app"
	"github.com/HaidaDaniel/release-watcher/internal/cli"
	"github.com/HaidaDaniel/release-watcher/internal/domain"
)

var updateWatcherFixtures = flag.Bool("update-watcher-fixtures", false, "rewrite synthetic watcher v1 examples")

type recordingChannel struct{ calls atomic.Int32 }

func (*recordingChannel) Name() string                         { return "telegram" }
func (n *recordingChannel) Send(context.Context, string) error { n.calls.Add(1); return nil }

// Pin the actual JSON sent over the SDK, including error flags. Replacements
// are shared across pages so a changed binding or cursor cannot be hidden.
type contractExamples struct {
	replacements []string
}

func (g *contractExamples) replace(t *testing.T, actual, alias string) {
	t.Helper()
	if actual == "" {
		t.Fatalf("empty value for %q", alias)
	}
	g.replacements = append(g.replacements, actual, alias)
}

func (g *contractExamples) pin(t *testing.T, name string, value any) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data := strings.NewReplacer(g.replacements...).Replace(string(raw)) + "\n"
	if !json.Valid([]byte(data)) || strings.Contains(data, testToken) || strings.Contains(data, "127.0.0.1") || strings.Contains(data, "/tmp/") {
		t.Fatalf("unsafe or invalid example %s", name)
	}
	path := filepath.Join("testdata", "release-watcher", "v1", name+".json")
	if *updateWatcherFixtures {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing example %s: %v", path, err)
	}
	if string(want) != data {
		t.Fatalf("contract changed in %s, review the wire response", path)
	}
}

func (g *contractExamples) pinTool(t *testing.T, name string, args any, r *sdkmcp.CallToolResult) {
	t.Helper()
	if r.StructuredContent == nil {
		t.Fatalf("%s has no structuredContent", name)
	}
	g.pin(t, name, map[string]any{"request": args, "result": map[string]any{"isError": r.IsError, "structuredContent": r.StructuredContent}})
}

func readWire[T any](t *testing.T, r *sdkmcp.CallToolResult) T {
	t.Helper()
	raw, err := json.Marshal(r.StructuredContent)
	if err != nil || r.IsError || r.StructuredContent == nil {
		t.Fatalf("failed tool %s %v", raw, err)
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestWatcherProtocolRoundTrip(t *testing.T) {
	f := newCatalog(t, 211, 1)
	dir := t.TempDir()
	var channel recordingChannel
	var minute atomic.Int64
	clock := func() time.Time { return time.Date(2026, 12, 1, 9, int(minute.Load()), 0, 0, time.UTC) }
	var env *catalogEnv
	var session *sdkmcp.ClientSession
	restart := func() {
		t.Helper()
		if session != nil {
			if err := session.Close(); err != nil {
				t.Fatal(err)
			}
			env.server.Close()
			if err := env.db.Close(); err != nil {
				t.Fatal(err)
			}
		}
		env = f.open(t, dir, true)
		env.svc.SetNow(clock)
		env.svc.SetNotifier(&channel)
		session = connect(t, env.server.URL+"/mcp", testToken)
	}
	restart()
	g := contractExamples{}
	g.replace(t, f.server.URL, "https://ncode.syosetu.com")
	addArgs := map[string]any{"url": fixtureURL}
	added := call(t, session, "add_watch", addArgs)
	a := readWire[app.AddResult](t, added)
	if !a.Created || a.BaselineReleases != 1 || a.ReleaseCount == nil || *a.ReleaseCount != 211 {
		t.Fatalf("initial add %+v", a)
	}
	g.replace(t, a.WatchID, "watch_fixture")
	g.replace(t, a.PublicationID, "pub_fixture")
	g.replace(t, a.WorkID, "work_fixture")
	g.pinTool(t, "add", addArgs, added)
	watch := map[string]any{"watch_id": a.WatchID}
	events := func(after string) *sdkmcp.CallToolResult {
		t.Helper()
		args := map[string]any{"watch_id": a.WatchID, "limit": 100}
		if after != "" {
			args["after"] = after
		}
		return call(t, session, "list_events", args)
	}
	assertSilent := func() {
		t.Helper()
		page := readWire[app.EventsResult](t, events(""))
		counts, e := env.svc.DeliveryCounts(t.Context())
		if e != nil || len(page.Events) != 0 || page.NextCursor != "" || counts != (app.NotificationCounts{}) || channel.calls.Load() != 0 {
			t.Fatalf("baseline side effects %+v %+v %v", page, counts, e)
		}
	}
	assertSilent()
	query := app.InventoryQuery{WatchID: a.WatchID, Limit: 100}
	inventory := func() *sdkmcp.CallToolResult { return call(t, session, "list_release_inventory", query) }
	partial := inventory()
	p := readWire[app.InventoryResult](t, partial)
	if p.Complete || len(p.Items) != 1 || p.TotalCount != 211 || p.ObservedAt == nil {
		t.Fatalf("partial %+v", p)
	}
	g.replace(t, p.SourceID, "src_fixture")
	g.replace(t, p.ObservedAt.Format(time.RFC3339Nano), clock().Format(time.RFC3339Nano))
	g.pinTool(t, "inventory-partial", query, partial)

	scan := func(wantEvents int) *sdkmcp.CallToolResult {
		t.Helper()
		minute.Add(1)
		r := call(t, session, "scan_watch", watch)
		result := readWire[app.ManualScanResult](t, r)
		if result.Error != nil || result.Partial || result.EventsCreated != wantEvents || result.WatchID != a.WatchID {
			t.Fatalf("scan %+v", result)
		}
		return r
	}
	f.update(211, 211)
	baseline := scan(0)
	g.pinTool(t, "recovered-baseline", watch, baseline)
	assertSilent()
	g.pinTool(t, "events-empty", map[string]any{"watch_id": a.WatchID, "limit": 100}, events(""))
	var firstQuery app.InventoryQuery
	var observed time.Time
	for i, n := range []int{100, 100, 11} {
		response := inventory()
		page := readWire[app.InventoryResult](t, response)
		if !page.Complete || page.TotalCount != 211 || page.ObservedAt == nil || len(page.Items) != n || (page.NextCursor == "") != (i == 2) {
			t.Fatalf("bad page %d", i+1)
		}
		if i == 0 {
			observed = *page.ObservedAt
			g.replace(t, observed.Format(time.RFC3339Nano), clock().Format(time.RFC3339Nano))
		} else if !observed.Equal(*page.ObservedAt) || query.Generation != page.Generation {
			t.Fatal("mixed observations")
		}
		if page.NextCursor != "" {
			g.replace(t, page.NextCursor, fmt.Sprintf("inventory-key-%d", i+1))
		}
		g.pinTool(t, fmt.Sprintf("inventory-page%d", i+1), query, response)
		if i == 1 {
			before := f.calls()
			restart()
			if replay := inventory(); replay.IsError || !reflect.DeepEqual(replay.StructuredContent, response.StructuredContent) || f.calls() != before {
				t.Fatal("second page changed across restart")
			}
			assertSilent()
		}
		query.After, query.Generation = page.NextCursor, page.Generation
		if i == 0 {
			firstQuery = query
		}
	}

	before := f.calls()
	duplicate := call(t, session, "add_watch", addArgs)
	dup := readWire[app.AddResult](t, duplicate)
	if dup.Created || dup.WatchID != a.WatchID || f.calls() != before {
		t.Fatal("duplicate add refetched or changed binding")
	}
	g.pinTool(t, "duplicate-add", addArgs, duplicate)
	assertSilent()

	var cursor string
	for i, step := range []struct {
		name, kind string
		count      int
		revised    bool
	}{
		{"added", "release.added", 212, false},
		{"changed", "release.updated", 212, true},
		{"removed", "release.removed", 211, true},
		{"reappeared", "release.added", 212, true},
	} {
		f.mu.Lock()
		f.revised = step.revised
		f.mu.Unlock()
		f.update(step.count, step.count)
		scan(1)
		response := events(cursor)
		page := readWire[app.EventsResult](t, response)
		if len(page.Events) != 1 || page.NextCursor == "" || page.NextCursor == cursor {
			t.Fatalf("%s events %+v", step.name, page)
		}
		var event struct {
			SchemaVersion string   `json:"schema_version"`
			ID            string   `json:"event_id"`
			Kind          string   `json:"event_type"`
			Releases      []string `json:"release_ids"`
			Dedupe        string   `json:"dedupe_key"`
		}
		if err := json.Unmarshal(page.Events[0], &event); err != nil {
			t.Fatal(err)
		}
		if event.SchemaVersion != "1.0" || event.ID != page.NextCursor || event.Kind != step.kind || len(event.Releases) != 1 || event.Releases[0] != "N1234A/212" {
			t.Fatalf("%s event %+v", step.name, event)
		}
		g.replace(t, event.ID, fmt.Sprintf("evt_fixture_%d", i+1))
		g.replace(t, event.Dedupe, fmt.Sprintf("%064x", i+1))
		request := map[string]any{"watch_id": a.WatchID, "limit": 100}
		if cursor != "" {
			request["after"] = cursor
		}
		g.pinTool(t, "events-"+step.name, request, response)
		if i == 1 {
			restart()
			replay := events(cursor)
			if replay.IsError || !reflect.DeepEqual(replay.StructuredContent, response.StructuredContent) {
				t.Fatal("event replay changed on restart")
			}
			g.pinTool(t, "events-duplicate", request, replay)
		}
		cursor = page.NextCursor
	}
	scan(0)
	if r := readWire[app.EventsResult](t, events(cursor)); len(r.Events) != 0 || r.NextCursor != "" {
		t.Fatal("replay emitted another event")
	}
	query = firstQuery
	stale := inventory()
	if !stale.IsError {
		t.Fatal("stale inventory cursor accepted")
	}
	g.pinTool(t, "inventory-stale", query, stale)
	bad := events("evt_missing")
	if !bad.IsError {
		t.Fatal("unknown cursor accepted")
	}
	g.pinTool(t, "bad-after", map[string]any{"watch_id": a.WatchID, "limit": 100, "after": "evt_missing"}, bad)
	assertCLIEvents(t, dir, a.WatchID, events(""), &g)
	counts, e := env.svc.DeliveryCounts(t.Context())
	if e != nil || counts.Pending != 4 || channel.calls.Load() != 0 {
		t.Fatalf("outbox %+v %v", counts, e)
	}
}

func assertCLIEvents(t *testing.T, dir, watch string, r *sdkmcp.CallToolResult, g *contractExamples) {
	t.Helper()
	var out, stderr bytes.Buffer
	args := []string{"events", "--watch", watch, "--json"}
	code := cli.Run(t.Context(), args, &out, &stderr, func(k string) string {
		if k == "RELEASE_WATCHER_STATE_DIR" {
			return dir
		}
		return ""
	})
	if code != 0 {
		t.Fatalf("CLI failed %d %s %s", code, stderr.String(), out.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(out.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if r.IsError || envelope["schema_version"] != "1.0" || envelope["ok"] != true || !reflect.DeepEqual(envelope["data"], r.StructuredContent) {
		t.Fatal("CLI envelope and SDK page differ")
	}
	g.pin(t, "events-cli", envelope)
	g.pinTool(t, "events-mcp", map[string]any{"watch_id": watch, "limit": 100}, r)
}

// A pre-ledger count event has no chapter identities. Preserve its raw v1
// payload, including extension fields unknown to the current event builder.
func TestLegacyV1EventAcrossUpgrade(t *testing.T) {
	f := newCatalog(t, 211, 0)
	dir := t.TempDir()
	env := f.open(t, dir, false)
	a, e := env.svc.Add(t.Context(), app.AddInput{URL: fixtureURL})
	if e != nil {
		t.Fatal(e)
	}
	show, e := env.svc.Show(t.Context(), a.WatchID)
	if e != nil {
		t.Fatal(e)
	}
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	previous, current, delta := int64(210), int64(211), int64(1)
	event := domain.Event{
		ID: "evt_count_only", Type: domain.EventReleaseAdded, SchemaVersion: "1.0", PublicationID: a.PublicationID,
		SourceID: show.Source.ID, WatchID: a.WatchID, ExternalWorkReference: a.ExternalWorkReference,
		PreviousCount: &previous, CurrentCount: &current, CountDelta: &delta,
		DedupeKey: "legacy-count-only", DetectedAt: at, CreatedAt: at,
	}
	raw := map[string]any{
		"schema_version": "1.0", "event_id": event.ID, "event_type": "release.added", "detected_at": at,
		"publication_id": a.PublicationID, "watch_id": a.WatchID, "source_id": show.Source.ID,
		"external_work_reference": "ncode:N1234A", "release_ids": []string{}, "releases": []any{},
		"previous_count": 210, "current_count": 211, "count_delta": 1, "dedupe_key": event.DedupeKey,
		"work":        map[string]any{"original_title": "Example", "publication_type": "wn"},
		"publication": map[string]any{"source_type": "naro", "original_url": fixtureURL, "status": "ongoing", "status_known": true},
		"url":         fixtureURL, "published_at": nil, "metadata_changes": nil, "fixture_extension": "preserved",
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	event.Payload = payload
	if ok, err := env.db.Queries().InsertEvent(t.Context(), &event); err != nil || !ok {
		t.Fatalf("legacy insert %v %v", ok, err)
	}
	env.server.Close()
	if err := env.db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "release-watcher.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TABLE publication_observation; DELETE FROM schema_migrations WHERE version=4;"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	before := f.calls()
	env = f.open(t, dir, false)
	session := connect(t, env.server.URL+"/mcp", testToken)
	args := map[string]any{"watch_id": a.WatchID}
	result := call(t, session, "list_events", args)
	page := readWire[app.EventsResult](t, result)
	if page.NextCursor != event.ID || len(page.Events) != 1 || !bytes.Equal(page.Events[0], payload) || f.calls() != before {
		t.Fatalf("altered legacy event %s", page.Events)
	}
	g := contractExamples{}
	g.replace(t, a.WatchID, "watch_fixture")
	g.replace(t, a.PublicationID, "pub_fixture")
	g.replace(t, show.Source.ID, "src_fixture")
	g.pinTool(t, "events-legacy-count", args, result)
}
