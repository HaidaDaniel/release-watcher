package app_test

import (
	"slices"
	"testing"

	"github.com/HaidaDaniel/release-watcher/internal/app"
)

func TestFirstCompleteCatalogIsSilent(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(211))
	n.showFirst(1)
	tg := newTelegramFixture(t)
	env := newNotifyEnv(t, n, tg)
	added := addNaro(t, env, nil)
	id := added.WatchID
	first := mustShow(t, env, id).Releases[0]
	n.showFirst(0)
	r := scanID(t, env, id)
	if r.Failed != 0 || r.EventsCreated != 0 || r.Results[0].Outcome != "baseline" {
		events, _ := env.svc.Events(t.Context(), app.EventQuery{})
		docs := decodeEvents(t, events)
		if len(docs) > 0 {
			t.Fatalf("first complete scan emitted %s for %d old IDs", docs[0].EventType, len(docs[0].ReleaseIDs))
		}
		t.Fatalf("recovery %+v", r)
	}
	q := env.store.Queries()
	rows, err := q.ListReleasesByPublication(t.Context(), added.PublicationID, true, 300)
	if err != nil || len(rows) != 211 {
		t.Fatalf("catalog %d err=%v", len(rows), err)
	}
	for _, row := range rows {
		if !row.IsBaseline || row.RemovedAt != nil || (row.ExternalID == first.ExternalID && row.ID != first.ID) {
			t.Fatalf("bad baseline %+v", row)
		}
	}
	if _, requests := tg.snapshot(); requests != 0 {
		t.Fatalf("baseline caused %d notifications", requests)
	}
	n.setChapters(chapterTitles(212))
	for _, want := range []int{1, 0} {
		if got := scanID(t, env, id); got.Failed != 0 || got.EventsCreated != want {
			t.Fatalf("212 scan %+v", got)
		}
	}
	events, e := env.svc.Events(t.Context(), app.EventQuery{})
	if e != nil {
		t.Fatal(e)
	}
	docs := decodeEvents(t, events)
	if len(docs) != 1 || docs[0].EventType != "release.added" || !slices.Equal(docs[0].ReleaseIDs, []string{"N2166FE/212"}) {
		t.Fatalf("events %+v", docs)
	}
	if _, requests := tg.snapshot(); requests != 1 {
		t.Fatalf("notifications %d", requests)
	}
}

func TestUnknownCatalogAndRepeatedPartialStaySilent(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(3))
	env := newTestEnv(t, n)
	added := addNaro(t, env, nil)
	execFixtureSQL(t, env, "DELETE FROM publication_observation")
	n.setChapters(chapterTitles(5))
	n.setFailCatalog(true)
	for _, limit := range []int{0, 1, 4, 0} {
		n.showFirst(limit)
		r := scanID(t, env, added.WatchID)
		n.setFailCatalog(false)
		show := mustShow(t, env, added.WatchID)
		if r.Failed != 0 || r.EventsCreated != 0 || len(show.Events) != 0 || len(show.Releases) < 3 {
			t.Fatalf("limit %d result %+v", limit, r)
		}
		for _, row := range show.Releases {
			if row.RemovedAt != nil {
				t.Fatalf("lost %s", row.ExternalID)
			}
		}
	}
	show := mustShow(t, env, added.WatchID)
	if !show.Observation.Complete || len(show.Releases) != 5 {
		t.Fatalf("recovery %+v", show)
	}
}

func TestTrustedCatalogFallbackAndTombstone(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(3))
	env := newTestEnv(t, n)
	a := addNaro(t, env, nil)
	last := func() app.ReleaseView {
		for _, row := range mustShow(t, env, a.WatchID).Releases {
			if row.ExternalID == "N2166FE/3" {
				return row
			}
		}
		t.Fatal("release history lost")
		return app.ReleaseView{}
	}
	original := last()
	n.setFailCatalog(true)
	for i := 0; i < 2; i++ {
		if r := scanID(t, env, a.WatchID); r.Failed != 0 || r.EventsCreated != 0 {
			t.Fatalf("fallback %+v", r)
		}
		o := mustShow(t, env, a.WatchID).Observation
		if o.Complete || o.LastGoodGeneration == nil || *o.LastGoodGeneration != 1 || len(o.Warnings) == 0 || last().RemovedAt != nil {
			t.Fatalf("fallback evidence %+v", o)
		}
		n.setFailCatalog(false)
		n.showFirst(1)
	}
	n.showFirst(0)
	if r := scanID(t, env, a.WatchID); r.EventsCreated != 0 || r.Results[0].Outcome != "baseline" {
		t.Fatalf("count recovery %+v", r)
	}
	n.setChapters(chapterTitles(2))
	if r := scanID(t, env, a.WatchID); r.EventsCreated != 1 || last().RemovedAt == nil {
		t.Fatalf("removal %+v", r)
	}
	n.setChapters(chapterTitles(3))
	n.showFirst(1)
	if r := scanID(t, env, a.WatchID); r.EventsCreated != 0 || last().RemovedAt == nil {
		t.Fatalf("short read %+v", r)
	}
	n.showFirst(0)
	if r := scanID(t, env, a.WatchID); r.EventsCreated != 1 {
		t.Fatalf("reappearance %+v", r)
	}
	restored := last()
	if restored.ID != original.ID || restored.RemovedAt != nil || !restored.FirstSeenAt.Equal(original.FirstSeenAt) || !restored.IsBaseline {
		t.Fatalf("changed identity %+v", restored)
	}
	if r := scanID(t, env, a.WatchID); r.EventsCreated != 0 {
		t.Fatal(r)
	}
	events, e := env.svc.Events(t.Context(), app.EventQuery{})
	if e != nil {
		t.Fatal(e)
	}
	docs := decodeEvents(t, events)
	if len(docs) != 2 || docs[0].EventType != "release.removed" || docs[1].EventType != "release.added" {
		t.Fatalf("transitions %+v", docs)
	}
}

func TestCountOnlyUntilFirstCompletePageSet(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(3))
	n.setFailCatalog(true)
	env := newTestEnv(t, n)
	id := addNaro(t, env, nil).WatchID
	n.setFailCatalog(false)
	for _, visible := range []int{1, 2} {
		n.showFirst(visible)
		r := scanID(t, env, id)
		show := mustShow(t, env, id)
		duplicate := addNaro(t, env, nil)
		if r.EventsCreated != 0 || r.Failed != 0 || show.Watch.Mode != "count_only" || duplicate.BaselineReleases != 3 || duplicate.WatchID != id || show.Observation.ObservedCount != int64(visible) || show.Observation.LastGoodGeneration != nil {
			t.Fatalf("premature promotion %+v %+v", show, duplicate)
		}
	}
	n.showFirst(0)
	r := scanID(t, env, id)
	show := mustShow(t, env, id)
	if r.EventsCreated != 0 || r.Failed != 0 || !show.Observation.Complete || len(show.Releases) != 3 || show.Watch.Mode != "catalog" {
		t.Fatalf("recovery %+v", show)
	}
}

func TestMetadataWhileEstablishingCatalog(t *testing.T) {
	for _, visible := range []int{0, 2} {
		n := newNaroFixture(t, chapterTitles(3))
		n.showFirst(1)
		env := newTestEnv(t, n)
		id := addNaro(t, env, nil).WatchID
		n.setMeta("Retitled", 0)
		n.showFirst(visible)
		if r := scanID(t, env, id); r.Failed != 0 || r.EventsCreated != 2 {
			t.Fatalf("metadata on recovery %+v", r)
		}
		n.showFirst(0)
		if r := scanID(t, env, id); r.Failed != 0 || r.EventsCreated != 0 {
			t.Fatalf("replay %+v", r)
		}
		show := mustShow(t, env, id)
		events := decodeEvents(t, &app.EventsResult{Events: show.Events})
		types := map[string]int{}
		for _, e := range events {
			types[e.EventType]++
		}
		if len(events) != 2 || types["publication.status_changed"] != 1 || types["publication.metadata_changed"] != 1 || show.Work.OriginalTitle != "Retitled" || show.Publication.Status != "completed" || len(show.Releases) != 3 {
			t.Fatalf("metadata history %+v", events)
		}
	}
}

func TestVisibleAdditionSurvivesMixedFallback(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(211))
	env := newTestEnv(t, n)
	a := addNaro(t, env, nil)
	n.setChapters(chapterTitles(213))
	for _, step := range []struct {
		visible   int
		countOnly bool
		events    int
		active    int64
	}{
		{212, false, 1, 212}, {0, true, 0, 212}, {0, false, 0, 213}, {0, false, 0, 213},
	} {
		n.showFirst(step.visible)
		n.setFailCatalog(step.countOnly)
		r := scanID(t, env, a.WatchID)
		active, err := env.store.Queries().CountActiveReleases(t.Context(), a.PublicationID)
		if r.Failed != 0 || r.EventsCreated != step.events || err != nil || active != step.active {
			t.Fatalf("step %+v scan %+v active=%d err=%v", step, r, active, err)
		}
	}
	events, e := env.svc.Events(t.Context(), app.EventQuery{})
	if e != nil {
		t.Fatal(e)
	}
	docs := decodeEvents(t, events)
	if len(docs) != 1 || docs[0].EventType != "release.added" || !slices.Equal(docs[0].ReleaseIDs, []string{"N2166FE/212"}) {
		t.Fatalf("mixed events %+v", docs)
	}
}
