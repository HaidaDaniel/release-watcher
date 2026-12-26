package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/release-watcher/internal/domain"
	"github.com/HaidaDaniel/release-watcher/internal/store"
)

type InventoryQuery struct {
	WatchID    string `json:"watch_id" jsonschema:"Watch ID returned by list_watches or add_watch"`
	Limit      int    `json:"limit" jsonschema:"Number of items, from 1 to 100"`
	Generation string `json:"generation,omitempty" jsonschema:"Generation returned on the first page, required with after"`
	After      string `json:"after,omitempty" jsonschema:"Opaque next_cursor of the previous inventory page"`
}

// ListReleaseInventory reads the binding, observation and page from one SQLite
// snapshot. Legacy rows remain readable, with unknown observation time.
func (s *Service) ListReleaseInventory(ctx context.Context, in InventoryQuery) (*InventoryResult, *Error) {
	if strings.TrimSpace(in.WatchID) == "" || in.Limit < 1 || in.Limit > 100 {
		return nil, newError("invalid_argument", "watch_id and limit between 1 and 100 required", nil)
	}
	if len(in.After) > 1024 || (in.After != "" && in.Generation == "") {
		return nil, newError("invalid_cursor", "inventory continuation requires a cursor and generation", nil)
	}
	var page *InventoryResult
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		b, err := s.loadBundle(ctx, q, in.WatchID)
		if err != nil {
			return err
		}
		observation, err := q.GetObservation(ctx, b.publication.ID)
		if err != nil {
			return err
		}
		page = &InventoryResult{
			SchemaVersion: "1.0", WatchID: b.watch.ID, PublicationID: b.publication.ID, SourceID: b.source.ID,
			ExternalWorkReference: externalWorkReference(b.source), CanonicalSource: string(b.source.Kind) + "/" + b.source.ExternalID,
			Generation: "unknown", Items: make([]InventoryItem, 0, in.Limit),
		}
		if b.source.Kind == domain.SourceNaro {
			page.CanonicalSource = "narou/" + strings.ToLower(b.source.ExternalID)
		}
		if observation != nil {
			page.Generation = fmt.Sprintf("g%d", observation.Generation)
			page.ObservedAt = &observation.ObservedAt
			page.Complete = observation.Complete
		}
		if in.Generation != "" && in.Generation != page.Generation {
			return newError("stale_generation", "inventory generation changed, restart from the first page", nil)
		}
		afterID := ""
		if in.After != "" {
			encoded, _, _ := strings.Cut(in.After, ".")
			id, err := base64.RawURLEncoding.DecodeString(encoded)
			if err != nil || len(id) == 0 || page.cursor(string(id)) != in.After {
				return newError("invalid_cursor", "inventory cursor does not match this watch and observation", nil)
			}
			afterID = string(id)
		}
		rows, before, total, err := q.InventoryPage(ctx, page.PublicationID, afterID, in.Limit)
		if errors.Is(err, store.ErrNotFound) || (err == nil && afterID != "" && len(rows) == 0) {
			return newError("invalid_cursor", "inventory cursor has no continuation", nil)
		}
		if err != nil {
			return err
		}
		page.TotalCount = total
		if observation != nil && !page.Complete {
			page.TotalCount = max(total, observation.ReportedCount)
		}
		if len(rows) > in.Limit {
			rows = rows[:in.Limit]
			page.NextCursor = page.cursor(rows[len(rows)-1].ID)
		}
		for i, row := range rows {
			item := InventoryItem{ExternalID: row.ExternalID, Kind: string(row.Kind), Title: row.Title,
				Order: before + int64(i) + 1, Removed: row.RemovedAt != nil, UpdatedAt: row.SourceUpdatedAt}
			if row.Number != nil {
				if n, err := strconv.ParseInt(*row.Number, 10, 64); err == nil && n > 0 {
					item.Number = &n
				}
			}
			page.Items = append(page.Items, item)
		}
		return nil
	})
	if err != nil {
		return nil, mapError(err)
	}
	return page, nil
}

// The checksum catches mixed and damaged cursors across restarts. The SQL
// seek independently scopes every lookup to the requested publication.
func (p *InventoryResult) cursor(id string) string {
	at := ""
	if p.ObservedAt != nil {
		at = p.ObservedAt.UTC().Format(time.RFC3339Nano)
	}
	key := strings.Join([]string{"inventory-v1", p.WatchID, p.PublicationID, p.SourceID, p.Generation, at, id}, "\x00")
	digest := sha256.Sum256([]byte(key))
	return base64.RawURLEncoding.EncodeToString([]byte(id)) + "." + base64.RawURLEncoding.EncodeToString(digest[:])
}
