package duckstore

import (
	"context"
	"path/filepath"
	"testing"
)

func TestUpsertOccurrencesRepeatedID(t *testing.T) {
	s, err := Connect(filepath.Join(t.TempDir(), "t.duckdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()

	res, err := s.UpsertOccurrences(ctx, "r1", []map[string]any{
		{"occurrenceID": "a", "catalogNumber": "1"},
		{"occurrenceID": "b", "catalogNumber": "2"},
		{"occurrenceID": "a", "catalogNumber": "3"},
	})
	if err != nil || res.Inserted != 2 {
		t.Fatalf("res = %+v, err = %v; want 2 inserted", res, err)
	}
	var got string
	if err := s.DB.QueryRow(`SELECT "catalogNumber" FROM occurrence WHERE "occurrenceID" = 'a'`).Scan(&got); err != nil || got != "3" {
		t.Errorf("catalogNumber = %q, %v; want the last one", got, err)
	}
}

func TestDeleteNotSeenOccurrenceByPrefix(t *testing.T) {
	s, err := Connect(filepath.Join(t.TempDir(), "t.duckdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for run, docs := range map[string][]map[string]any{
		"old": {{"occurrenceID": "gone", "datasetID": "gbif:x"}, {"occurrenceID": "ipt", "datasetID": "gbif_tag"}},
		"new": {{"occurrenceID": "kept", "datasetID": "gbif:x"}},
	} {
		if _, err := s.UpsertOccurrences(ctx, run, docs); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.DeleteNotSeenOccurrenceByPrefix(ctx, "gbif:", "new"); err != nil || n != 1 {
		t.Fatalf("removed %d, %v; want 1", n, err)
	}
	var left int
	if err := s.DB.QueryRow(`SELECT count(*) FROM occurrence WHERE "occurrenceID" IN ('ipt', 'kept')`).Scan(&left); err != nil || left != 2 {
		t.Errorf("left = %d, %v; want 2", left, err)
	}
}
