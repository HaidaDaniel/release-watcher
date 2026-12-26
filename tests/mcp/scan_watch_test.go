package mcp_test

import (
	"fmt"

	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaidaDaniel/release-watcher/internal/app"
	rwmcp "github.com/HaidaDaniel/release-watcher/internal/mcp"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestScanWatchWriteGate(t *testing.T) {
	f := newCatalog(t, 3, 3)
	dir := t.TempDir()
	rw := f.open(t, dir, true)
	now := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	rw.svc.SetNow(func() time.Time { return now })
	a, e := rw.svc.Add(t.Context(), app.AddInput{URL: fixtureURL})
	if e != nil {
		t.Fatal(e)
	}
	args := map[string]any{"watch_id": a.WatchID}
	ro := f.open(t, dir, false)
	reader := connect(t, ro.server.URL+"/mcp", testToken)
	before := f.calls()
	if toolNames(t, reader)["scan_watch"] {
		t.Fatal("read-only server advertised scan")
	}
	r, err := reader.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: "scan_watch", Arguments: args})
	if (err == nil && !r.IsError) || f.calls() != before {
		t.Fatal("read-only scan accepted")
	}
	session := connect(t, rw.server.URL+"/mcp", testToken)
	if !toolNames(t, session)["scan_watch"] {
		t.Fatal("write server missing scan_watch")
	}

	reject := func(id, code string) app.ManualScanResult {
		t.Helper()
		r := call(t, session, "scan_watch", map[string]any{"watch_id": id})
		var result app.ManualScanResult
		decode(t, r, &result)
		if !r.IsError || result.Error == nil || result.Error.Code != code {
			t.Fatalf("want %s got %+v", code, result)
		}
		return result
	}
	rejected := reject(a.WatchID, "scan_rate_limited")
	if rejected.NextAllowedAt == nil || !rejected.NextAllowedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("cadence %+v", rejected)
	}
	now = now.Add(time.Minute)
	if _, e := rw.svc.Pause(t.Context(), a.WatchID); e != nil {
		t.Fatal(e)
	}
	reject(a.WatchID, "watch_inactive")
	if _, e := rw.svc.Resume(t.Context(), a.WatchID); e != nil {
		t.Fatal(e)
	}
	reject("", "invalid_argument")
	for _, invalid := range []any{map[string]any{}, map[string]any{"watch_id": a.WatchID, "all": true}, map[string]any{"watch_id": []string{a.WatchID}}} {
		result, err := session.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: "scan_watch", Arguments: invalid})
		if err == nil && !result.IsError {
			t.Fatalf("accepted %v", invalid)
		}
	}
	if f.calls() != before {
		t.Fatalf("denied requests fetched source %d times", f.calls()-before)
	}
	f.update(4, 1)
	var partial app.ManualScanResult
	decode(t, call(t, session, "scan_watch", args), &partial)
	if !partial.Partial || partial.Error != nil || partial.Generation != "g2" || partial.WatchID != a.WatchID || partial.PublicationID != a.PublicationID || partial.NextAllowedAt == nil || !partial.NextAllowedAt.Equal(now.Add(time.Minute)) || partial.LastSuccessAt == nil || !partial.LastSuccessAt.Equal(now) {
		t.Fatalf("partial %+v", partial)
	}
	if _, e := rw.svc.Pause(t.Context(), a.WatchID); e != nil {
		t.Fatal(e)
	}
	if _, e := rw.svc.Resume(t.Context(), a.WatchID); e != nil {
		t.Fatal(e)
	}
	reject(a.WatchID, "scan_rate_limited")
	now = now.Add(time.Minute)
	f.update(4, 4)
	var full app.ManualScanResult
	decode(t, call(t, session, "scan_watch", args), &full)
	if full.Error != nil || full.Partial || full.Generation != "g3" || full.EventsCreated != 1 || f.calls() != before+4 {
		t.Fatalf("full %+v calls %d", full, f.calls()-before)
	}
	if _, e := rw.svc.Remove(t.Context(), a.WatchID); e != nil {
		t.Fatal(e)
	}
	reject(a.WatchID, "watch_inactive")
	if f.calls() != before+4 {
		t.Fatal("removed watch fetched")
	}
}

func TestScanWatchOverlapAndDeadline(t *testing.T) {
	for _, scenario := range []string{"overlap", "timeout", "pause"} {
		t.Run(scenario, func(t *testing.T) {
			timeout := scenario == "timeout"
			pause := scenario == "pause"
			env := newEnv(t, true)
			started, finish, canceled := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var calls atomic.Int32
			feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if n == 2 {
					close(started)
					select {
					case <-r.Context().Done():
						close(canceled)
						return
					case <-finish:
					}
				}
				fmt.Fprintf(w, `<rss version="2.0"><channel><title>Local</title><item><title>Entry</title><guid>%d</guid></item></channel></rss>`, n)
			}))
			defer feed.Close()
			defer closeIfOpen(finish)
			now := time.Date(2026, 11, 2, 11, 0, 0, 0, time.UTC)
			env.svc.SetNow(func() time.Time { return now })
			interval := time.Minute
			a, e := env.svc.Add(t.Context(), app.AddInput{URL: feed.URL + "/feed", Interval: &interval})
			if e != nil {
				t.Fatal(e)
			}
			now = now.Add(time.Minute)
			endpoint := env.server.URL + "/mcp"
			if timeout {
				srv, err := rwmcp.New(env.svc, rwmcp.Config{Token: testToken, WriteEnabled: true, RequestTimeout: 300 * time.Millisecond}, nil)
				if err != nil {
					t.Fatal(err)
				}
				ts := httptest.NewServer(srv.Handler())
				defer ts.Close()
				endpoint = ts.URL + "/mcp"
			}
			session := connect(t, endpoint, testToken)
			args := map[string]any{"watch_id": a.WatchID}
			done := make(chan error, 1)
			go func() {
				result, err := session.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: "scan_watch", Arguments: args})
				if err == nil && result.IsError {
					err = fmt.Errorf("tool error %v", result.StructuredContent)
				}
				done <- err
			}()
			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal("fetch did not start")
			}
			if timeout {
				select {
				case <-canceled:
				case <-time.After(3 * time.Second):
					t.Fatal("source was not canceled by deadline")
				}
			} else {
				var denied app.ManualScanResult
				decode(t, call(t, session, "scan_watch", args), &denied)
				if denied.Error == nil || denied.Error.Code != "locked" {
					t.Fatalf("overlap %+v", denied)
				}
				if _, e := env.svc.Scan(t.Context(), app.ScanOptions{Mode: "due"}); e == nil || e.Code != "locked" {
					t.Fatalf("scheduler overlap %v", e)
				}
				if pause {
					if _, err := env.svc.Pause(t.Context(), a.WatchID); err != nil {
						t.Fatal(err)
					}
				}
				close(finish)
			}
			select {
			case err := <-done:
				if !timeout && !pause && err != nil {
					t.Fatal(err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("tool did not finish")
			}
			var shown app.ShowResult
			deadline := time.Now().Add(2 * time.Second)
			for {
				decode(t, call(t, session, "get_watch", args), &shown)
				if len(shown.Scans) >= 2 || time.Now().After(deadline) {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if len(shown.Scans) != 2 || shown.Observation == nil {
				t.Fatalf("status %+v", shown)
			}
			if timeout {
				if shown.Observation.Generation != 1 || shown.Watch.LastErrorCategory == nil || *shown.Watch.LastErrorCategory != "source_timeout" || len(shown.Events) != 0 {
					t.Fatalf("failed status %+v", shown)
				}
			} else if pause {
				if shown.Watch.Enabled || len(shown.Events) != 0 || shown.Observation.Generation != 1 {
					t.Fatalf("committed after pause %+v", shown)
				}
				if _, err := env.svc.Resume(t.Context(), a.WatchID); err != nil {
					t.Fatal(err)
				}
			} else if shown.Observation.Generation != 2 || len(shown.Events) != 1 {
				t.Fatalf("successful status %+v", shown)
			}
			var retry app.ManualScanResult
			decode(t, call(t, session, "scan_watch", args), &retry)
			if retry.Error == nil || retry.Error.Code != "scan_rate_limited" || retry.NextAllowedAt == nil || calls.Load() != 2 {
				t.Fatalf("retry %+v calls %d", retry, calls.Load())
			}
		})
	}
}

func closeIfOpen(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

func TestScanWatchRechecksSourceAndServerLimits(t *testing.T) {
	f := newCatalog(t, 3, 3)
	env := f.open(t, t.TempDir(), true)
	now := time.Date(2026, 11, 10, 11, 0, 0, 0, time.UTC)
	env.svc.SetNow(func() time.Time { return now })
	a, e := env.svc.Add(t.Context(), app.AddInput{URL: fixtureURL})
	if e != nil {
		t.Fatal(e)
	}
	before := f.calls()
	now = now.Add(time.Minute)
	denied := false
	env.naro.CatalogApproved = &denied
	srv, err := rwmcp.New(env.svc, rwmcp.Config{Token: testToken, WriteEnabled: true, MutationBurst: 1, MutationRate: 0.01}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	session := connect(t, ts.URL+"/mcp", testToken)
	for _, code := range []string{"source_policy_denied", "mcp_rate_limited"} {
		r := call(t, session, "scan_watch", map[string]any{"watch_id": a.WatchID})
		var result app.ManualScanResult
		decode(t, r, &result)
		if !r.IsError || result.Error == nil || result.Error.Code != code || result.NextAllowedAt == nil || f.calls() != before {
			t.Fatalf("denial %s %+v", code, result)
		}
		if code == "source_policy_denied" && (!result.Partial || !result.NextAllowedAt.Equal(now.Add(time.Hour)) || result.Generation != "g1") {
			t.Fatalf("backoff %+v", result)
		}
	}
}
