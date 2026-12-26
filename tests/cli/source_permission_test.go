package cli_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/HaidaDaniel/release-watcher/internal/cli"
)

func TestCLINaroPermissions(t *testing.T) {
	const (
		novel   = "https://ncode.syosetu.com/n1234a/"
		api     = "RELEASE_WATCHER_NARO_API_APPROVED"
		catalog = "RELEASE_WATCHER_NARO_CATALOG_APPROVED"
	)
	var calls atomic.Int32
	var forbidden atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/api/":
			if forbidden.Load() {
				io.WriteString(w, `[{"allcount":1},{"ncode":"N1234A","title":"Fixture","general_all_no":2}]`)
				return
			}
			io.WriteString(w, `[{"allcount":1},{"ncode":"N1234A","title":"Fixture","general_all_no":1}]`)
		case "/n1234a/":
			if forbidden.Load() {
				w.Header().Set("Content-Length", "2048")
				w.WriteHeader(http.StatusForbidden)
				io.WriteString(w, "Denied")
				return
			}
			io.WriteString(w, `<a class="p-eplist__subtitle" href="/n1234a/1/">One</a>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	env := testEnv(t)
	env["RELEASE_WATCHER_NARO_API_BASE"] = server.URL + "/api/"
	env["RELEASE_WATCHER_NARO_CATALOG_BASE"] = server.URL + "/"
	env["RELEASE_WATCHER_MAX_RETRIES"] = "2"
	run := func(exit int, args ...string) map[string]any {
		t.Helper()
		code, stdout, _ := runCLI(t, env, append(args, "--json")...)
		got := decodeEnvelope(t, stdout)
		if code != exit || got["schema_version"] != "1.0" {
			t.Fatalf("%v exit=%d requests=%d response=%s", args, code, calls.Load(), stdout)
		}
		if exit == cli.ExitError {
			if got["ok"] != false || got["error"].(map[string]any)["code"] != "source_policy_denied" {
				t.Fatalf("expected policy refusal, got %s", stdout)
			}
			return nil
		}
		return dataMap(t, got)
	}

	// A watch needs both grants, including on retries after a failed add.
	env[api] = "true"
	run(cli.ExitError, "add", novel)
	env[catalog] = "false"
	run(cli.ExitError, "add", novel)
	env[api], env[catalog] = "false", "true"
	run(cli.ExitError, "add", novel)
	if watches := run(cli.ExitOK, "list")["watches"].([]any); len(watches) != 0 || calls.Load() != 0 {
		t.Fatalf("denied add made %d requests, watches=%v", calls.Load(), watches)
	}

	env[api], env[catalog] = "true", "true"
	add := run(cli.ExitOK, "add", novel)
	id := add["watch_id"].(string)
	if add["created"] != true || add["baseline_releases"] != float64(1) || calls.Swap(0) != 2 {
		t.Fatalf("expected API and catalog baseline, got %v", add)
	}
	before := run(cli.ExitOK, "show", id)
	releases := before["releases"].([]any)
	if len(releases) != 1 || releases[0].(map[string]any)["removed_at"] != nil {
		t.Fatalf("invalid baseline %v", releases)
	}
	run(cli.ExitOK, "pause", id)
	run(cli.ExitOK, "resume", id) // Make the next scheduled check due now.
	env[catalog] = "false"
	for _, args := range [][]string{{"scan", "--due"}, {"scan", "--id", id}, {"scan", "--all"}} {
		scan := run(cli.ExitPartial, args...)
		results := scan["results"].([]any)
		if scan["failed"] != float64(1) || scan["events_created"] != float64(0) || len(results) != 1 {
			t.Fatalf("scan = %v", scan)
		}
		result := results[0].(map[string]any)
		if result["watch_id"] != id || result["outcome"] != "error" || result["error"].(map[string]any)["code"] != "source_policy_denied" {
			t.Fatalf("unexpected watch result = %v", result)
		}
		after := run(cli.ExitOK, "show", id)
		if calls.Load() != 0 || !reflect.DeepEqual(after["releases"], before["releases"]) ||
			!reflect.DeepEqual(after["events"], before["events"]) || after["watch"].(map[string]any)["last_error_category"] != "source_policy_denied" {
			t.Fatalf("revoked scan made %d requests, state=%v", calls.Load(), after)
		}
	}
	env[catalog] = "true"
	// A truncated 403 must win over a higher API count without retries or events.
	forbidden.Store(true)
	denied := run(cli.ExitPartial, "scan", "--id", id)
	state := run(cli.ExitOK, "show", id)
	if calls.Swap(0) != 2 || denied["events_created"] != float64(0) ||
		state["watch"].(map[string]any)["last_error_category"] != "source_forbidden" ||
		!reflect.DeepEqual(state["releases"], before["releases"]) || !reflect.DeepEqual(state["events"], before["events"]) {
		t.Fatalf("unexpected state after a truncated 403: %v", state)
	}
	forbidden.Store(false)
	if retry := run(cli.ExitOK, "scan", "--id", id); calls.Load() != 2 || retry["events_created"] != float64(0) {
		t.Fatalf("retry made %d requests, scan=%v", calls.Load(), retry)
	}
	recovered := run(cli.ExitOK, "show", id)
	current := recovered["releases"].([]any)
	if len(current) != 1 || current[0].(map[string]any)["id"] != releases[0].(map[string]any)["id"] ||
		current[0].(map[string]any)["removed_at"] != nil || recovered["watch"].(map[string]any)["last_error_category"] != nil {
		t.Fatalf("unexpected recovery state %v", recovered)
	}
}
