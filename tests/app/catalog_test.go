package app_test

import (
	"testing"

	"github.com/HaidaDaniel/release-watcher/internal/app"
)

func TestInventoryPartialLegacyAndTies(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(211))
	n.showFirst(1)
	env := newTestEnv(t, n)
	a := addNaro(t, env, nil)
	in := app.InventoryQuery{WatchID: a.WatchID, Limit: 1}
	read := func() *app.InventoryResult {
		t.Helper()
		p, e := env.svc.ListReleaseInventory(t.Context(), in)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	if p := read(); p.Complete || p.TotalCount != 211 || len(p.Items) != 1 || p.NextCursor != "" {
		t.Fatalf("partial %+v", p)
	}
	n.showFirst(0)
	n.setChapters(chapterTitles(4))
	scanID(t, env, a.WatchID)
	execFixtureSQL(t, env, "DELETE FROM publication_observation; UPDATE release SET number = NULL")
	seen := map[string]bool{}
	for i := 1; i <= 4; i++ {
		p := read()
		if p.Complete || p.Generation != "unknown" || p.ObservedAt != nil || p.TotalCount != 4 || len(p.Items) != 1 || p.Items[0].Number != nil || p.Items[0].Order != int64(i) || seen[p.Items[0].ExternalID] || (p.NextCursor == "") != (i == 4) {
			t.Fatalf("tie %d %+v", i, p)
		}
		seen[p.Items[0].ExternalID] = true
		in.After, in.Generation = p.NextCursor, p.Generation
	}
}
