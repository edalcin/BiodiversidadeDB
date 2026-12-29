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

func TestUpsertTaxaReplacesAndRemoves(t *testing.T) {
	s, err := Connect(filepath.Join(t.TempDir(), "t.duckdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	taxon := func(id, name string, vernaculars ...string) map[string]any {
		var v []map[string]any
		for _, n := range vernaculars {
			v = append(v, map[string]any{"vernacularName": n})
		}
		return map[string]any{
			"taxonID": id, "scientificName": name, "datasetID": "flora", "namePublishedInYear": int64(1753), "vernacularname": v,
			"distribution": map[string]any{"origin": "Nativa", "occurrence": []string{"BR-RJ", "BR-SP"}},
		}
	}

	if _, err := s.UpsertTaxa(ctx, "r1", []map[string]any{taxon("1", "Aus bus", "a", "b"), taxon("2", "Aus cus", "c")}); err != nil {
		t.Fatal(err)
	}
	// A new version of the checklist: 1 changes, 2 is gone, 3 is new.
	res, err := s.UpsertTaxa(ctx, "r2", []map[string]any{taxon("1", "Aus dus", "z"), taxon("3", "Aus eus")})
	if err != nil || res != (UpsertResult{Inserted: 1, Updated: 1}) {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if n, err := s.DeleteNotSeenTaxon(ctx, "flora", "r2"); err != nil || n != 1 {
		t.Fatalf("removed %d, %v; want 1", n, err)
	}

	var got string
	err = s.DB.QueryRow(`SELECT string_agg(concat_ws('|', t."taxonID", "scientificName", "namePublishedInYear", d."occurrence"::VARCHAR,
		(SELECT string_agg("vernacularName", ',') FROM taxon_vernacular_name v WHERE v."taxonID" = t."taxonID")), ' ; ' ORDER BY t."taxonID")
		FROM taxon t JOIN taxon_distribution d ON d."taxonID" = t."taxonID"`).Scan(&got)
	want := "1|Aus dus|1753|[BR-RJ, BR-SP]|z ; 3|Aus eus|1753|[BR-RJ, BR-SP]"
	if err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}

func TestUpsertDatasets(t *testing.T) {
	s, err := Connect(filepath.Join(t.TempDir(), "t.duckdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for _, l := range []struct {
		run  string
		docs []map[string]any
	}{
		{"r1", []map[string]any{
			{"datasetID": "afr", "dwcaVersion": "1.9"}, {"datasetID": "gbif:gone"}, {"datasetID": "gbif:kept"}}},
		{"r2", []map[string]any{
			{"datasetID": "afr", "dwcaVersion": "1.10", "creators": []string{"Ana", "Bia"}, "westBoundingCoordinate": -47.5}}},
		{"r3", []map[string]any{{"datasetID": "gbif:kept"}}},
	} {
		if err := s.UpsertDatasets(ctx, l.run, l.docs); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteNotSeenDatasetByPrefix(ctx, "gbif:", "r3"); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := s.DB.QueryRow(`SELECT string_agg(concat_ws('|', "datasetID", "dwcaVersion", "creators"[2], "westBoundingCoordinate", "ingestRunId"), ' ' ORDER BY "datasetID") FROM dataset`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "afr|1.10|Bia|-47.5|r2 gbif:kept|r3"; got != want {
		t.Errorf("dataset = %q, want %q", got, want)
	}
}
