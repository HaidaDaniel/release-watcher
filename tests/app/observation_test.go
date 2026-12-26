package app_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/HaidaDaniel/release-watcher/internal/app"
	"github.com/HaidaDaniel/release-watcher/internal/store"
)

func chapterTitles(n int) []string {
	titles := make([]string, n)
	for i := range titles {
		titles[i] = fmt.Sprintf("Chapter %d", i+1)
	}
	return titles
}

func (n *naroFixture) showFirst(limit int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.visible = limit
}

func mustShow(t *testing.T, env *testEnv, id string) *app.ShowResult {
	t.Helper()
	r, e := env.svc.Show(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func TestObservationRecovery(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(211))
	n.showFirst(1)
	env := newTestEnv(t, n)
	id := addNaro(t, env, nil).WatchID
	first := mustShow(t, env, id)
	if !slices.Contains(first.Source.FieldsAvailable, "release_catalog_partial") {
		t.Fatal("missing partial flag")
	}
	o := first.Observation
	if o == nil || o.Generation != 1 || o.Complete || o.LastGoodGeneration != nil || o.ObservedCount != 1 || o.ReportedCount != 211 || len(o.Warnings) == 0 || o.ObservedAt.IsZero() {
		t.Fatalf("initial observation %+v", o)
	}
	if err := env.store.Close(); err != nil {
		t.Fatal(err)
	}
	env = openServiceForConfig(t, env.cfg, n)
	n.showFirst(0)
	// Force the transaction to abort after the ledger write.
	execFixtureSQL(t, env, `CREATE TRIGGER interrupt BEFORE INSERT ON release BEGIN SELECT RAISE(ABORT, 'interrupted'); END`)
	if failed := scanID(t, env, id); failed.Failed != 1 {
		t.Fatal(failed)
	}
	failed := mustShow(t, env, id)
	if len(failed.Releases) != 1 || failed.Observation.Generation != 1 || failed.Observation.Complete || failed.Observation.LastGoodGeneration != nil || !slices.Contains(failed.Source.FieldsAvailable, "release_catalog_partial") {
		t.Fatalf("failed scan changed trust %+v", failed.Observation)
	}
	execFixtureSQL(t, env, "DROP TRIGGER interrupt")
	result := scanID(t, env, id)
	recovered := mustShow(t, env, id)
	if result.Failed != 0 || slices.Contains(recovered.Source.FieldsAvailable, "release_catalog_partial") {
		t.Fatalf("stale fields after recovery: %v", recovered.Source.FieldsAvailable)
	}

	o = recovered.Observation
	count, err := env.store.Queries().CountActiveReleases(t.Context(), recovered.Publication.ID)
	if err != nil || count != 211 || o.Generation != 2 || !o.Complete || o.LastGoodGeneration == nil || *o.LastGoodGeneration != 2 || o.ObservedCount != 211 || len(o.Warnings) > 0 {
		t.Fatalf("after retry %+v count=%d err=%v", o, count, err)
	}
	n.setFailCatalog(true)
	scanID(t, env, id)
	o = mustShow(t, env, id).Observation
	if o.Generation != 3 || o.Complete || o.LastGoodGeneration == nil || *o.LastGoodGeneration != 2 || o.Mode != "count_only" || len(o.Warnings) == 0 {
		t.Fatalf("degraded %+v", o)
	}
}

func execFixtureSQL(t *testing.T, env *testEnv, stmt string) {
	t.Helper()
	db, err := sql.Open("sqlite", env.cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(stmt); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaThreeBackupAndInterruptedUpgrade(t *testing.T) {
	ctx := t.Context()
	n := newNaroFixture(t, chapterTitles(2))
	env := newTestEnv(t, n)
	added := addNaro(t, env, nil)
	execFixtureSQL(t, env, "DROP TABLE publication_observation; DELETE FROM schema_migrations WHERE version=4;")
	backup := filepath.Join(t.TempDir(), "v3.rwbackup")
	b, e := env.svc.Backup(ctx, backup, false)
	if e != nil || b.SchemaVersion != 3 {
		t.Fatalf("backup %+v %v", b, e)
	}
	if err := env.store.Close(); err != nil {
		t.Fatal(err)
	}
	r, e := app.Restore(ctx, env.cfg, backup, true)
	if e != nil || r.SchemaVersion != 3 {
		t.Fatalf("restore %+v %v", r, e)
	}
	execFixtureSQL(t, env, `CREATE TRIGGER fail_upgrade BEFORE INSERT ON schema_migrations BEGIN SELECT RAISE(ABORT, 'interrupted'); END`)
	if st, err := store.Open(ctx, env.cfg.DBPath); err == nil {
		st.Close()
		t.Fatal("migration unexpectedly succeeded")
	}
	if v, err := store.InspectSchema(ctx, env.cfg.DBPath); err != nil || v != 3 {
		t.Fatalf("rollback %d %v", v, err)
	}
	execFixtureSQL(t, env, "DROP TRIGGER fail_upgrade")
	// CREATE TABLE has no IF NOT EXISTS, so retry also proves DDL rollback.
	for i := 0; i < 2; i++ {
		env = openServiceForConfig(t, env.cfg, n)
		if v, err := env.store.SchemaVersion(ctx); err != nil || v != 4 {
			t.Fatalf("upgrade %d %v", v, err)
		}
		show := mustShow(t, env, added.WatchID)
		if show.Observation != nil || len(show.Releases) != 2 {
			t.Fatalf("legacy read %+v", show)
		}
		if i == 0 {
			if err := env.store.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	n.setFailAPI(true)
	if scanID(t, env, added.WatchID).Failed != 1 || mustShow(t, env, added.WatchID).Observation != nil {
		t.Fatal("failed scan upgraded legacy rows")
	}
	n.setFailAPI(false)
	scanID(t, env, added.WatchID)
	if o := mustShow(t, env, added.WatchID).Observation; o == nil || o.Generation != 1 || !o.Complete {
		t.Fatalf("first proof %+v", o)
	}
}

func TestObservationConcurrentShow(t *testing.T) {
	n := newNaroFixture(t, chapterTitles(1))
	env := newTestEnv(t, n)
	id := addNaro(t, env, nil).WatchID
	reader := openServiceForConfig(t, env.cfg, n)
	done := make(chan error, 1)
	ctx := t.Context()
	go func() {
		for i := 2; i <= 12; i++ {
			n.setChapters(chapterTitles(i))
			r, e := env.svc.Scan(ctx, app.ScanOptions{Mode: "id", ID: id})
			if e != nil || r.Failed != 0 {
				done <- fmt.Errorf("scan %+v %v", r, e)
				return
			}
		}
		done <- nil
	}()
	for {
		show := mustShow(t, reader, id)
		o := show.Observation
		if o == nil || o.Generation != int64(len(show.Releases)) || o.ObservedCount != *show.Publication.ReleaseCount || o.ObservedCount != o.Generation {
			t.Fatalf("mixed snapshot %+v releases=%d", o, len(show.Releases))
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			if got := mustShow(t, reader, id).Observation.Generation; got != 12 {
				t.Fatalf("generation %d", got)
			}
			return
		default:
		}
	}
}
