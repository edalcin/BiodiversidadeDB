package duckstore

import (
	"context"
	"fmt"
)

// DeleteNotSeenTaxon removes taxon rows scoped to datasetID that were not
// touched by runID (i.e. no longer present in the source), along with their
// extension rows. Each delete commits on its own because DuckDB checks foreign
// keys against committed data (see upsert).
func (s *Store) DeleteNotSeenTaxon(ctx context.Context, datasetID, runID string) (int64, error) {
	for _, table := range extensionTables {
		q := fmt.Sprintf(`DELETE FROM %s WHERE "taxonID" IN (
			SELECT "taxonID" FROM taxon WHERE "datasetID" = ? AND "ingestRunId" <> ?
		)`, table)
		if _, err := s.DB.ExecContext(ctx, q, datasetID, runID); err != nil {
			return 0, fmt.Errorf("delete %s not-seen: %w", table, err)
		}
	}

	res, err := s.DB.ExecContext(ctx, `DELETE FROM taxon WHERE "datasetID" = ? AND "ingestRunId" <> ?`, datasetID, runID)
	if err != nil {
		return 0, fmt.Errorf("delete taxon not-seen: %w", err)
	}
	return res.RowsAffected()
}

// DeleteNotSeenDatasetByPrefix removes the metadata of datasets whose IDs
// start with prefix and that were not touched by runID.
func (s *Store) DeleteNotSeenDatasetByPrefix(ctx context.Context, prefix, runID string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM dataset WHERE starts_with("datasetID", ?) AND "ingestRunId" <> ?`, prefix, runID)
	return err
}

// DeleteNotSeenOccurrenceByPrefix is DeleteNotSeenOccurrence for a source that
// spans many datasets, whose datasetIDs share a prefix.
func (s *Store) DeleteNotSeenOccurrenceByPrefix(ctx context.Context, prefix, runID string) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM occurrence WHERE starts_with("datasetID", ?) AND "ingestRunId" <> ?`, prefix, runID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteNotSeenOccurrence removes occurrence rows scoped to datasetID that
// were not touched by runID.
func (s *Store) DeleteNotSeenOccurrence(ctx context.Context, datasetID, runID string) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM occurrence WHERE "datasetID" = ? AND "ingestRunId" <> ?`, datasetID, runID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
