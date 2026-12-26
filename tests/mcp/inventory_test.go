package mcp_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/release-watcher/internal/app"
	"github.com/HaidaDaniel/release-watcher/internal/config"
	rwmcp "github.com/HaidaDaniel/release-watcher/internal/mcp"
	"github.com/HaidaDaniel/release-watcher/internal/source"
	"github.com/HaidaDaniel/release-watcher/internal/source/httpx"
	"github.com/HaidaDaniel/release-watcher/internal/store"
)

const fixtureURL = "https://ncode.syosetu.com/n1234a/"

type catalogFixture struct {
	server                   *httptest.Server
	mu                       sync.Mutex
	total, visible, requests int
	revised                  bool
}

func newCatalog(t *testing.T, total, visible int) *catalogFixture {
	t.Helper()
	f := &catalogFixture{total: total, visible: visible}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests++
		switch r.URL.Path {
		case "/api/":
			fmt.Fprintf(w, `[{"allcount":1},{"title":"Example","ncode":"N1234A","general_all_no":%d,"novel_type":1,"end":1}]`, f.total)
		case "/n1234a/":
			page, _ := strconv.Atoi(r.URL.Query().Get("p"))
			for i := (page-1)*100 + 1; i <= min(f.visible, page*100); i++ {
				title := fmt.Sprintf("Chapter %d", i)
				if f.revised && i == 212 {
					title += " (revised)"
				}
				fmt.Fprintf(w, `<a class="p-eplist__subtitle" href="/n1234a/%d/">%s</a>`, i, title)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *catalogFixture) update(total, visible int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.total, f.visible = total, visible
}

func (f *catalogFixture) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

type catalogEnv struct {
	naro   *source.NaroAdapter
	svc    *app.Service
	db     *store.Store
	server *httptest.Server
}

func (f *catalogFixture) open(t *testing.T, dir string, write bool) *catalogEnv {
	t.Helper()
	cfg := config.Config{StateDir: dir, DBPath: filepath.Join(dir, "release-watcher.db"), LockPath: filepath.Join(dir, "scan.lock"), DefaultInterval: time.Hour, Location: time.UTC, HTTPTimeout: time.Second}
	db, err := store.Open(t.Context(), cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	client := httpx.New(httpx.Config{AllowPrivateHosts: true, Timeout: cfg.HTTPTimeout, MaxBodyBytes: 1 << 20})
	naro := source.NewNaro(client)
	naro.APIBase = f.server.URL + "/api/"
	naro.CatalogBase = f.server.URL + "/"
	svc := app.New(cfg, db, source.NewRegistryWithAdapters(naro, source.NewFeed(client)), nil)
	server, err := rwmcp.New(svc, rwmcp.Config{Token: testToken, WriteEnabled: write}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return &catalogEnv{naro: naro, svc: svc, db: db, server: ts}
}

func TestInventoryDiscovery(t *testing.T) {
	f := newCatalog(t, 211, 211)
	env := f.open(t, t.TempDir(), false)
	session := connect(t, env.server.URL+"/mcp", testToken)
	a, e := env.svc.Add(t.Context(), app.AddInput{URL: fixtureURL})
	if e != nil {
		t.Fatal(e)
	}
	var show app.ShowResult
	decode(t, call(t, session, "get_watch", map[string]any{"watch_id": a.WatchID}), &show)
	if len(show.Releases) != 200 || !toolNames(t, session)["list_release_inventory"] {
		t.Fatalf("get_watch returned %d of 211, tools=%v", len(show.Releases), toolNames(t, session))
	}

	before := f.calls()
	query := app.InventoryQuery{WatchID: a.WatchID, Limit: 100}
	read := func(in app.InventoryQuery) app.InventoryResult {
		t.Helper()
		r := call(t, session, "list_release_inventory", in)
		body, err := json.Marshal(r.StructuredContent)
		var page app.InventoryResult
		if r.IsError || err != nil || json.Unmarshal(body, &page) != nil {
			t.Fatalf("inventory %s %v", body, err)
		}
		return page
	}
	var first app.InventoryResult
	for i, size := range []int{100, 100, 11} {
		page := read(query)
		if i == 0 {
			first = page
		}
		if page.SchemaVersion != "1.0" || page.WatchID != a.WatchID || page.PublicationID != a.PublicationID || page.SourceID != show.Source.ID || page.CanonicalSource != "narou/n1234a" || page.ExternalWorkReference != "ncode:N1234A" || !page.Complete || page.Generation != first.Generation || page.Generation == "" || page.ObservedAt == nil || !page.ObservedAt.Equal(*first.ObservedAt) || page.TotalCount != 211 || len(page.Items) != size || (page.NextCursor == "") != (i == 2) {
			t.Fatalf("page %d size %d generation %s", i, len(page.Items), page.Generation)
		}
		for j, item := range page.Items {
			n := int64(i*100 + j + 1)
			if item.Number == nil || *item.Number != n || item.Order != n || item.ExternalID != fmt.Sprintf("N1234A/%d", n) || item.Kind != "chapter" || item.Removed || item.Title == nil || *item.Title != fmt.Sprintf("Chapter %d", n) {
				t.Fatalf("order %d item %+v", n, item)
			}
		}
		query.Generation, query.After = page.Generation, page.NextCursor
	}
	if !reflect.DeepEqual(first, read(app.InventoryQuery{WatchID: a.WatchID, Limit: 100})) || f.calls() != before {
		t.Fatal("read side effects or unstable cursor")
	}
	reject := func(q app.InventoryQuery, want string) {
		t.Helper()
		r := call(t, session, "list_release_inventory", q)
		var response struct {
			Error app.ErrorView `json:"error"`
		}
		decode(t, r, &response)
		if !r.IsError || response.Error.Code != want {
			t.Fatalf("expected %s got %+v", want, response)
		}
	}
	for _, limit := range []int{-1, 0, 101} {
		reject(app.InventoryQuery{WatchID: a.WatchID, Limit: limit}, "invalid_argument")
	}
	another := newFeedFixture(t, "x", "y")
	feed, err := env.svc.Add(t.Context(), app.AddInput{URL: another.server.URL + "/feed.xml"})
	if err != nil {
		t.Fatal(err)
	}
	query.After = first.NextCursor
	wrong := query
	wrong.WatchID = feed.WatchID
	reject(wrong, "invalid_cursor")
	wrong = query
	wrong.Generation = ""
	reject(wrong, "invalid_cursor")
	wrong = query
	wrong.After += "bad"
	reject(wrong, "invalid_cursor")
	f.update(210, 210)
	scan, e := env.svc.Scan(t.Context(), app.ScanOptions{Mode: "id", ID: a.WatchID})
	if e != nil || scan.EventsCreated != 1 {
		t.Fatalf("scan %+v %v", scan, e)
	}
	reject(query, "stale_generation")
	query.Generation = "g2"
	reject(query, "invalid_cursor")
	query.Generation, query.After = "", ""
	for i := 0; i < 3; i++ {
		p := read(query)
		if p.TotalCount != 211 || !p.Complete || p.Generation == first.Generation {
			t.Fatalf("restart total %d", p.TotalCount)
		}
		query.After, query.Generation = p.NextCursor, p.Generation
		if i == 2 && (len(p.Items) != 11 || !p.Items[10].Removed || p.Items[10].ExternalID != "N1234A/211") {
			t.Fatalf("tombstone %+v", p.Items)
		}
	}
	var legacy app.EventsResult
	decode(t, call(t, session, "list_events", map[string]any{"watch_id": a.WatchID}), &legacy)
	if len(legacy.Events) != 1 || legacy.NextCursor == "" {
		t.Fatalf("legacy %+v", legacy)
	}
	reject(app.InventoryQuery{WatchID: a.WatchID, Limit: 1, Generation: query.Generation, After: legacy.NextCursor}, "invalid_cursor")
}
