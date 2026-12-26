package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/HaidaDaniel/release-watcher/internal/domain"
)

func (q *Queries) CreateSource(ctx context.Context, s *domain.Source) error {
	if !s.Kind.Valid() {
		return fmt.Errorf("store: invalid source kind %q", s.Kind)
	}
	if s.ExternalID == "" {
		return fmt.Errorf("store: source external id is required")
	}
	fields, err := json.Marshal(nonNilStrings(s.FieldsAvailable))
	if err != nil {
		return fmt.Errorf("store: encode source fields: %w", err)
	}
	_, err = q.q.ExecContext(ctx,
		`INSERT INTO source (id, kind, uri, external_id, fields_available, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.ID, string(s.Kind), s.URI, s.ExternalID, string(fields),
		formatTime(s.CreatedAt), formatTime(s.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("store: create source: %w", err)
	}
	return nil
}

func (q *Queries) GetSource(ctx context.Context, id string) (*domain.Source, error) {
	var (
		s               domain.Source
		kind            string
		fields          string
		created, update string
	)
	err := q.q.QueryRowContext(ctx,
		`SELECT id, kind, uri, external_id, fields_available, created_at, updated_at
		 FROM source WHERE id = ?`, id,
	).Scan(&s.ID, &kind, &s.URI, &s.ExternalID, &fields, &created, &update)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: get source: %w", err)
	}
	s.Kind = domain.SourceKind(kind)
	if err := json.Unmarshal([]byte(fields), &s.FieldsAvailable); err != nil {
		return nil, fmt.Errorf("store: decode source fields: %w", err)
	}
	s.FieldsAvailable = nonNilStrings(s.FieldsAvailable)
	if s.CreatedAt, err = parseTime(created); err != nil {
		return nil, err
	}
	if s.UpdatedAt, err = parseTime(update); err != nil {
		return nil, err
	}
	return &s, nil
}

func (q *Queries) GetSourceByKindExternal(ctx context.Context, kind domain.SourceKind, externalID string) (*domain.Source, error) {
	var id string
	err := q.q.QueryRowContext(ctx,
		`SELECT id FROM source WHERE kind = ? AND external_id = ?`,
		string(kind), externalID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: find source: %w", err)
	}
	return q.GetSource(ctx, id)
}

func (q *Queries) UpdateSourceFields(ctx context.Context, id string, fields []string, now time.Time) error {
	data, err := json.Marshal(nonNilStrings(fields))
	if err != nil {
		return err
	}
	res, err := q.q.ExecContext(ctx,
		`UPDATE source SET fields_available = ?, updated_at = ? WHERE id = ?`,
		string(data), formatTime(now), id,
	)
	if err != nil {
		return fmt.Errorf("store: update source fields: %w", err)
	}
	return expectOne(res)
}

// RecordObservation advances this publication's generation inside the same
// transaction as its releases. Only a complete catalogue advances trust.
func (q *Queries) RecordObservation(ctx context.Context, publicationID string, o domain.Observation) error {
	warnings, err := json.Marshal(nonNilStrings(o.Warnings))
	if err != nil {
		return err
	}
	_, err = q.q.ExecContext(ctx, `
 INSERT INTO publication_observation
 (publication_id, generation, observed_at, observed_count, reported_count, mode, complete, warnings, last_good_generation)
 VALUES (?, 1, ?, ?, ?, ?, ?, ?, CASE WHEN ? THEN 1 END)
 ON CONFLICT(publication_id) DO UPDATE SET
 generation = generation + 1, observed_at = excluded.observed_at,
 observed_count = excluded.observed_count, reported_count = excluded.reported_count,
 mode = excluded.mode, complete = excluded.complete, warnings = excluded.warnings,
 last_good_generation = CASE WHEN excluded.complete THEN generation + 1 ELSE last_good_generation END`,
		publicationID, formatTime(o.ObservedAt), o.ObservedCount, o.ReportedCount, o.Mode, o.Complete, string(warnings), o.Complete)
	if err != nil {
		return fmt.Errorf("store: record observation: %w", err)
	}
	return nil
}

// GetObservation returns nil without error for publications predating the ledger.
func (q *Queries) GetObservation(ctx context.Context, publicationID string) (*domain.Observation, error) {
	var o domain.Observation
	var at, warnings string
	err := q.q.QueryRowContext(ctx, `SELECT generation, observed_at, observed_count, reported_count,
 mode, complete, warnings, last_good_generation FROM publication_observation WHERE publication_id = ?`, publicationID).
		Scan(&o.Generation, &at, &o.ObservedCount, &o.ReportedCount, &o.Mode, &o.Complete, &warnings, &o.LastGoodGeneration)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: read observation: %w", err)
	}
	if o.ObservedAt, err = parseTime(at); err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(warnings), &o.Warnings); err != nil {
		return nil, err
	}
	return &o, nil
}
