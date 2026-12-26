package app

import (
	"context"
	"encoding/json"

	"github.com/HaidaDaniel/release-watcher/internal/store"
)

func (s *Service) Show(ctx context.Context, watchID string) (*ShowResult, *Error) {
	var result *ShowResult
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		var err error
		result, err = s.showSnapshot(ctx, q, watchID)
		return err
	})
	return result, mapError(err)
}

func (s *Service) showSnapshot(ctx context.Context, q *store.Queries, watchID string) (*ShowResult, error) {
	b, err := s.loadBundle(ctx, q, watchID)
	if err != nil {
		return nil, err
	}
	observation, err := q.GetObservation(ctx, b.publication.ID)
	if err != nil {
		return nil, err
	}
	releases, err := q.ListReleasesByPublication(ctx, b.publication.ID, true, 200)
	if err != nil {
		return nil, err
	}
	events, err := q.ListEvents(ctx, store.EventFilter{WatchID: watchID, Limit: 20, Descending: true})
	if err != nil {
		return nil, err
	}
	scans, err := q.ListScanRunsByWatch(ctx, watchID, 10)
	if err != nil {
		return nil, err
	}

	releaseViews := make([]ReleaseView, 0, len(releases))
	for i := range releases {
		releaseViews = append(releaseViews, s.releaseView(&releases[i]))
	}
	eventViews := make([]json.RawMessage, 0, len(events))
	for _, event := range events {
		payload, payloadErr := rawEventPayload(event)
		if payloadErr != nil {
			return nil, payloadErr
		}
		eventViews = append(eventViews, payload)
	}
	scanViews := make([]ScanRunView, 0, len(scans))
	for i := range scans {
		scanViews = append(scanViews, s.scanRunView(&scans[i]))
	}

	return &ShowResult{
		Observation: observation,
		Watch:       s.watchView(b),
		Work:        s.workView(b.work),
		Publication: s.publicationView(b.publication),
		Source:      s.sourceView(b.source),
		Releases:    releaseViews,
		Events:      eventViews,
		Scans:       scanViews,
	}, nil
}
