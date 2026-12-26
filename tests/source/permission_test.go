package source_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/HaidaDaniel/release-watcher/internal/domain"
	"github.com/HaidaDaniel/release-watcher/internal/source"
	"github.com/HaidaDaniel/release-watcher/internal/source/httpx"
)

func requireRefusal(t *testing.T, snapshot *source.Snapshot, err error, code string) {
	t.Helper()
	e, ok := err.(*source.Error)
	if snapshot != nil || !ok || e.Code != code || e.Temporary {
		t.Fatalf("want permanent %s and no snapshot, got snapshot=%t, err=%v", code, snapshot != nil, err)
	}
}

func TestNaroPolicyBeforeTransport(t *testing.T) {
	// No transport is needed to evaluate the policy. Cancellation also
	// prevents any network access if the policy ever regresses.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	const novel = "https://ncode.syosetu.com/n2166fe/"
	adapter := source.NewNaro(testClient())
	snapshot, err := adapter.Fetch(ctx, novel)
	requireRefusal(t, snapshot, err, source.CodePolicyDenied)
	adapter.APIApproved = new(true)
	snapshot, err = adapter.Fetch(ctx, novel)
	requireRefusal(t, snapshot, err, source.CodePolicyDenied)
	adapter.CatalogApproved = new(true)
	adapter.APIBase = "http://127.0.0.1:9999/api/"
	snapshot, err = adapter.Fetch(ctx, novel) // One override cannot activate the live catalog.
	requireRefusal(t, snapshot, err, source.CodePolicyDenied)
	adapter.CatalogBase = "https://127.0.0.1.example.test/"
	snapshot, err = adapter.Fetch(ctx, novel)
	requireRefusal(t, snapshot, err, source.CodePolicyDenied)
}

func TestFeedCannotFetchNaro(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reg := source.NewRegistry(testClient())
	for _, raw := range []string{
		"https://ncode.syosetu.com/not-a-novel",
		"https://API.SYOSETU.COM.:443/feed",
		"https://syosetu.com/",
		"https://other.syosetu.com/rss",
	} {
		snapshot, err := reg.Fetch(ctx, raw)
		requireRefusal(t, snapshot, err, source.CodePolicyDenied)
		for _, kind := range []domain.SourceKind{domain.SourceRSS, domain.SourceAtom} {
			snapshot, err := reg.FetchByKind(ctx, kind, raw)
			requireRefusal(t, snapshot, err, source.CodePolicyDenied)
		}
	}
}

func TestFeedRedirectPolicy(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/denied":
			http.Redirect(w, r, "https://ncode.syosetu.com./n2166fe/", http.StatusFound)
		case "/permitted":
			http.Redirect(w, r, "/rss", http.StatusFound)
		case "/rss":
			io.WriteString(w, `<rss><channel><title>Fixture</title></channel></rss>`)
		}
	}))
	defer server.Close()

	// A one-request cap independently prevents following the external URL.
	client := httpx.New(httpx.Config{AllowPrivateHosts: true, MaxRedirects: 1, MaxRetries: 2})
	snapshot, err := source.NewFeed(client).Fetch(t.Context(), server.URL+"/denied")
	requireRefusal(t, snapshot, err, source.CodePolicyDenied)
	if calls.Load() != 1 {
		t.Fatalf("policy denial retried: %d requests", calls.Load())
	}
	snapshot, err = source.NewFeed(testClient()).Fetch(t.Context(), server.URL+"/permitted")
	if err != nil || snapshot.SourceKind != domain.SourceRSS || calls.Load() != 3 {
		t.Fatalf("permitted RSS redirect: %+v %v calls=%d", snapshot, err, calls.Load())
	}
}

func TestNaroRefusalNeverDegradesToCountOnly(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rejectAt int32
		status   int
		location string
		want     string
	}{
		{"API redirect", 1, http.StatusFound, "/next", source.CodePolicyDenied},
		{"catalog redirect", 2, http.StatusTemporaryRedirect, "/next", source.CodePolicyDenied},
		{"later page redirect", 3, http.StatusFound, "/next", source.CodePolicyDenied},
		{"missing location", 2, http.StatusFound, "", source.CodePolicyDenied},
		{"malformed location", 2, http.StatusFound, "/wrong%", source.CodePolicyDenied},
		{"catalog denied by source", 2, http.StatusForbidden, "", source.CodeForbidden},
		{"oversized refusal", 2, http.StatusUnauthorized, "", source.CodeForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if n > tc.rejectAt {
					http.Error(w, "unexpected request", http.StatusBadRequest)
					return
				}
				switch n {
				case tc.rejectAt:
					if tc.location != "" {
						w.Header().Set("Location", tc.location)
					}
					w.WriteHeader(tc.status)
					if tc.status == http.StatusUnauthorized {
						io.WriteString(w, strings.Repeat("x", 65537))
					}
				case 1:
					io.WriteString(w, `[{"allcount":1},{"ncode":"N2166FE","general_all_no":101}]`)
				default:
					io.WriteString(w, catalogHTML(1, 100))
				}
			}))
			defer server.Close()
			adapter := source.NewNaro(httpx.New(httpx.Config{AllowPrivateHosts: true, MaxBodyBytes: 65536, MaxRetries: 1, MaxRedirects: 3}))
			adapter.APIBase, adapter.CatalogBase = server.URL+"/api/", server.URL+"/"
			snapshot, err := adapter.Fetch(t.Context(), "https://ncode.syosetu.com/n2166fe/")
			requireRefusal(t, snapshot, err, tc.want)
			if calls.Load() != tc.rejectAt {
				t.Fatalf("unexpected request after refusal: %d", calls.Load())
			}
		})
	}
}
