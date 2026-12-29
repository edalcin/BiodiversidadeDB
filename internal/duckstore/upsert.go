package duckstore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/marcboeker/go-duckdb/v2"
)

// taxonColumns and occurrenceColumns list every fixed Darwin Core column, in
// the exact order used to build INSERT statements. Keep in sync with schema.go.
var taxonColumns = []string{
	"taxonID", "scientificName", "scientificNameAuthorship", "acceptedNameUsageID", "parentNameUsageID",
	"originalNameUsageID", "kingdom", "phylum", "class", "order", "family", "genus", "subgenus",
	"specificEpithet", "infraspecificEpithet", "taxonRank", "verbatimTaxonRank", "nomenclaturalCode",
	"taxonomicStatus", "nomenclaturalStatus", "namePublishedIn", "namePublishedInYear", "higherClassification",
	"taxonRemarks", "references", "modified", "canonicalName", "flatScientificName", "datasetID", "datasetName",
	"ingestRunId", "ingestedAt",
}

var occurrenceColumns = []string{
	"occurrenceID", "basisOfRecord", "catalogNumber", "recordNumber", "recordedBy", "individualCount", "sex",
	"lifeStage", "occurrenceStatus", "preparations", "associatedMedia", "associatedSequences", "associatedTaxa",
	"eventDate", "eventTime", "year", "month", "day", "verbatimEventDate", "habitat", "samplingProtocol",
	"fieldNumber", "fieldNotes", "eventRemarks", "continent", "country", "countryCode", "stateProvince",
	"county", "municipality", "locality", "verbatimLocality", "minimumElevationInMeters", "maximumElevationInMeters",
	"verbatimElevation", "minimumDepthInMeters", "maximumDepthInMeters", "decimalLatitude", "decimalLongitude",
	"geodeticDatum", "coordinateUncertaintyInMeters", "coordinatePrecision", "verbatimCoordinates",
	"verbatimLatitude", "verbatimLongitude", "georeferencedBy", "georeferenceProtocol",
	"georeferenceVerificationStatus", "identifiedBy", "dateIdentified", "identificationRemarks", "taxonID",
	"scientificName", "scientificNameAuthorship", "kingdom", "phylum", "class", "order", "family", "genus",
	"specificEpithet", "infraspecificEpithet", "taxonRank", "vernacularName", "taxonRemarks", "institutionCode",
	"collectionCode", "ownerInstitutionCode", "datasetName", "datasetID", "informationWithheld",
	"dataGeneralizations", "dynamicProperties", "otherCatalogNumbers", "occurrenceRemarks",
	"hasSuspectCoordinates", "ingestRunId", "ingestedAt",
}

var datasetColumns = []string{
	"datasetID", "dwcaVersion", "title", "pubDate", "organizationName", "creators", "contacts", "citation",
	"license", "rights", "abstract", "keywords", "language", "geographicCoverage", "westBoundingCoordinate",
	"eastBoundingCoordinate", "northBoundingCoordinate", "southBoundingCoordinate", "taxonomicCoverage",
	"temporalCoverage", "maintenanceUpdateFrequency", "alternateIdentifiers", "packageId", "dwcaUrl", "logoUrl",
	"metadataCreated", "ingestRunId",
}

var extensionTables = []string{
	"taxon_distribution", "taxon_species_profile", "taxon_vernacular_name",
	"taxon_reference", "taxon_types_and_specimen", "taxon_resource_relationship",
}

// UpsertResult reports how many rows a batch inserted versus updated.
type UpsertResult struct {
	Inserted int64
	Updated  int64
}

// nonTextColumns are the taxon, occurrence and dataset columns whose DuckDB type is not
// VARCHAR. Keep in sync with schema.go.
var nonTextColumns = map[string]bool{
	"modified": true, "ingestedAt": true, "eventDate": true, "dateIdentified": true,
	"individualCount": true, "year": true, "month": true, "day": true,
	"decimalLatitude": true, "decimalLongitude": true, "coordinateUncertaintyInMeters": true,
	"hasSuspectCoordinates": true,
	"creators": true, "contacts": true, "keywords": true, "alternateIdentifiers": true,
	"westBoundingCoordinate": true, "eastBoundingCoordinate": true,
	"northBoundingCoordinate": true, "southBoundingCoordinate": true,
}

// stage bulk-loads rows into a temporary copy of table, without constraints,
// and returns its name. The Appender writes columns directly, far faster than
// INSERT with parameters, but cannot replace existing rows; hence the staging.
func stage(ctx context.Context, conn *sql.Conn, table string, cols []string, rows [][]driver.Value) (string, error) {
	name := "stage_" + table
	quoted := `"` + strings.Join(cols, `","`) + `"`
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(
		`CREATE OR REPLACE TEMP TABLE %s AS SELECT %s FROM %s LIMIT 0`, name, quoted, table)); err != nil {
		return "", fmt.Errorf("create %s: %w", name, err)
	}
	err := conn.Raw(func(dc any) (err error) {
		app, err := duckdb.NewAppender(dc.(driver.Conn), "temp", "main", name)
		if err != nil {
			return err
		}
		defer func() {
			if cerr := app.Close(); err == nil {
				err = cerr
			}
		}()
		for _, r := range rows {
			if err := app.AppendRow(r...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("append to %s: %w", name, err)
	}
	return name, nil
}

// insertStaged copies a staged table into its destination.
func insertStaged(ctx context.Context, conn *sql.Conn, table, staged string, cols []string) error {
	quoted := `"` + strings.Join(cols, `","`) + `"`
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (%s) SELECT %s FROM %s`, table, quoted, quoted, staged)); err != nil {
		return fmt.Errorf("batch insert %s: %w", table, err)
	}
	return nil
}

// upsert replaces the rows of table matching docs by primary key (cols[0]).
// children are tables with a foreign key to it: their rows for the same keys
// are deleted first and then loaded from the given rows.
//
// Those deletes are committed on their own: DuckDB checks foreign keys against
// committed data, so deleting children and parent in one transaction always
// fails. The rest runs in a single transaction. A crash in between leaves some
// taxa without extension rows until the next run, which redoes the source
// because this one was not recorded as successful.
func (s *Store) upsert(ctx context.Context, table string, cols []string, docs []map[string]any, children []childRows) (UpsertResult, error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return UpsertResult{}, err
	}
	defer conn.Close()

	rows := make([][]driver.Value, len(docs))
	for i, d := range docs {
		rows[i] = columnValues(d, cols)
	}
	staged, err := stage(ctx, conn, table, cols, rows)
	if err != nil {
		return UpsertResult{}, err
	}

	pk := cols[0]
	matching := fmt.Sprintf(`WHERE "%s" IN (SELECT "%s" FROM %s)`, pk, pk, staged)
	var updated int64
	if err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT count(*) FROM %s %s`, table, matching)).Scan(&updated); err != nil {
		return UpsertResult{}, fmt.Errorf("check existing %s: %w", table, err)
	}
	if updated > 0 {
		for _, c := range children {
			if _, err := conn.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s %s`, c.table, matching)); err != nil {
				return UpsertResult{}, fmt.Errorf("delete %s: %w", c.table, err)
			}
		}
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return UpsertResult{}, err
	}
	defer tx.Rollback() //nolint:errcheck

	if updated > 0 {
		if _, err := conn.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s %s`, table, matching)); err != nil {
			return UpsertResult{}, fmt.Errorf("delete existing %s rows: %w", table, err)
		}
	}
	if err := insertStaged(ctx, conn, table, staged, cols); err != nil {
		return UpsertResult{}, err
	}
	for _, c := range children {
		if len(c.rows) == 0 {
			continue
		}
		staged, err := stage(ctx, conn, c.table, c.cols, c.rows)
		if err != nil {
			return UpsertResult{}, err
		}
		if err := insertStaged(ctx, conn, c.table, staged, c.cols); err != nil {
			return UpsertResult{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return UpsertResult{}, err
	}
	return UpsertResult{Inserted: int64(len(docs)) - updated, Updated: updated}, nil
}

// lastByID keeps the last document of each ID. Publishers repeat IDs, and a
// repeat within one INSERT violates the primary key and fails the whole
// source; across batches the last one already wins.
func lastByID(docs []map[string]any, key string) []map[string]any {
	pos := make(map[any]int, len(docs))
	out := make([]map[string]any, 0, len(docs))
	for _, d := range docs {
		if i, ok := pos[d[key]]; ok {
			out[i] = d
			continue
		}
		pos[d[key]] = len(out)
		out = append(out, d)
	}
	return out
}

// columnValues returns the values of doc in column order. The Appender does
// not cast, so values of VARCHAR columns are always turned into text.
func columnValues(doc map[string]any, cols []string) []driver.Value {
	values := make([]driver.Value, len(cols))
	for i, c := range cols {
		v := doc[c]
		if v == nil || nonTextColumns[c] {
			values[i] = v
			continue
		}
		s, ok := v.(string)
		if !ok {
			s = fmt.Sprint(v)
		}
		values[i] = strings.ToValidUTF8(s, "\uFFFD") // DuckDB rejects invalid UTF-8
	}
	return values
}

// UpsertTaxa writes a batch of taxon documents plus their extension rows
// (distribution, vernacular names, species profile, references, types and
// specimen, resource relationships) inside one transaction.
func (s *Store) UpsertTaxa(ctx context.Context, runID string, docs []map[string]any) (UpsertResult, error) {
	if len(docs) == 0 {
		return UpsertResult{}, nil
	}
	docs = lastByID(docs, "taxonID")
	stampRun(docs, runID)
	res, err := s.upsert(ctx, "taxon", taxonColumns, docs, taxonExtensionRows(docs))
	if err != nil {
		return UpsertResult{}, fmt.Errorf("upsert taxa: %w", err)
	}
	return res, nil
}

// UpsertOccurrences writes a batch of occurrence documents inside one transaction.
func (s *Store) UpsertOccurrences(ctx context.Context, runID string, docs []map[string]any) (UpsertResult, error) {
	if len(docs) == 0 {
		return UpsertResult{}, nil
	}
	docs = lastByID(docs, "occurrenceID")
	stampRun(docs, runID)
	res, err := s.upsert(ctx, "occurrence", occurrenceColumns, docs, nil)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("upsert occurrences: %w", err)
	}
	return res, nil
}

// UpsertDatasets writes the metadata of the datasets loaded by runID.
func (s *Store) UpsertDatasets(ctx context.Context, runID string, docs []map[string]any) error {
	if len(docs) == 0 {
		return nil
	}
	docs = lastByID(docs, "datasetID")
	stampRun(docs, runID)
	if _, err := s.upsert(ctx, "dataset", datasetColumns, docs, nil); err != nil {
		return fmt.Errorf("upsert datasets: %w", err)
	}
	return nil
}

func stampRun(docs []map[string]any, runID string) {
	now := time.Now().UTC()
	for _, d := range docs {
		d["ingestRunId"] = runID
		d["ingestedAt"] = now
	}
}

// childRows are the rows to load into a table with a foreign key to taxon.
type childRows struct {
	table string
	cols  []string
	rows  [][]driver.Value
}

// taxonExtensionRows builds the extension rows of the enriched taxon docs.
// They carry the shapes produced by taxa_transform.go's normalize* helpers:
// "distribution" (map), "speciesprofile" (map with nested "lifeForm" map),
// "vernacularname"/"reference"/"typesandspecimen"/"othernames" ([]map).
func taxonExtensionRows(docs []map[string]any) []childRows {
	distribution := childRows{table: "taxon_distribution", cols: []string{
		"taxonID", "origin", "endemism", "phytogeographicDomains", "vegetationType", "countryCode", "occurrence"}}
	profile := childRows{table: "taxon_species_profile", cols: []string{"taxonID", "lifeForm", "habitat"}}
	for _, doc := range docs {
		id := doc["taxonID"]
		if dist, ok := doc["distribution"].(map[string]any); ok && dist != nil {
			distribution.rows = append(distribution.rows, []driver.Value{id,
				strVal(dist["origin"]), strVal(dist["Endemism"]),
				sliceVal(strSlice(dist["phytogeographicDomains"])),
				sliceVal(strSlice(dist["vegetationType"])),
				sliceVal(strSlice(dist["countryCode"])),
				sliceVal(strSlice(dist["occurrence"])),
			})
		}
		if prof, ok := doc["speciesprofile"].(map[string]any); ok && prof != nil {
			inner, _ := prof["lifeForm"].(map[string]any)
			profile.rows = append(profile.rows, []driver.Value{id,
				sliceVal(strSlice(inner["lifeForm"])), sliceVal(strSlice(inner["habitat"])),
			})
		}
	}

	out := []childRows{distribution, profile}
	for _, l := range []struct {
		table, docKey string
		cols, keys    []string
	}{
		{"taxon_vernacular_name", "vernacularname",
			[]string{"vernacularName", "language", "locality"}, nil},
		{"taxon_reference", "reference",
			[]string{"bibliographicCitation", "title", "creator", "date", "type", "identifier"}, nil},
		{"taxon_types_and_specimen", "typesandspecimen",
			[]string{"locality", "recordedBy", "catalogNumber", "collectionCode", "source", "typeStatus"}, nil},
		{"taxon_resource_relationship", "othernames",
			[]string{"relatedTaxonID", "scientificName", "taxonomicStatus"},
			[]string{"taxonID", "scientificName", "taxonomicStatus"}},
	} {
		keys := l.keys
		if keys == nil {
			keys = l.cols
		}
		c := childRows{table: l.table, cols: append([]string{"taxonID"}, l.cols...)}
		for _, doc := range docs {
			items, _ := doc[l.docKey].([]map[string]any)
			for _, item := range items {
				row := []driver.Value{doc["taxonID"]}
				for _, k := range keys {
					row = append(row, strVal(item[k]))
				}
				c.rows = append(c.rows, row)
			}
		}
		out = append(out, c)
	}
	return out
}

func strVal(v any) any {
	if s, ok := v.(string); ok && s != "" {
		return strings.ToValidUTF8(s, "\uFFFD")
	}
	return nil
}

func strSlice(v any) []string {
	s, _ := v.([]string)
	return s
}

func sliceVal(s []string) any {
	if len(s) == 0 {
		return nil
	}
	return s
}
