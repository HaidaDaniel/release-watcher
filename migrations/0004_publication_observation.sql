-- Absence means unknown. A legacy watch or a release count cannot prove
-- that an entire catalogue was observed.
CREATE TABLE publication_observation (
    publication_id TEXT PRIMARY KEY NOT NULL REFERENCES publication(id) ON DELETE CASCADE,
    generation INTEGER NOT NULL CHECK (generation > 0 AND typeof(generation) = 'integer'),
    observed_at TEXT NOT NULL,
    observed_count INTEGER NOT NULL CHECK (observed_count >= 0),
    reported_count INTEGER NOT NULL CHECK (reported_count >= 0),
    mode TEXT NOT NULL CHECK (mode IN ('catalog', 'count_only')),
    complete INTEGER NOT NULL CHECK (complete IN (0, 1)),
    warnings TEXT NOT NULL,
    last_good_generation INTEGER CHECK (last_good_generation BETWEEN 1 AND generation),
    CHECK (complete = 0 OR (mode = 'catalog' AND observed_count = reported_count))
);
