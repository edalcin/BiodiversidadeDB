package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
)

const (
	// GBIFSourceTag identifies the foreign-collections download in ingest_runs.
	GBIFSourceTag = "gbif_colecoes_estrangeiras"

	// gbifDatasetPrefix marks the datasetID of rows that came from GBIF, so
	// they never mix with an IPT tag and can be cleaned up as one set.
	gbifDatasetPrefix = "gbif:"

	// gbifReuseWindow is how long an identical download of the same user is
	// reused instead of asking GBIF to build another one.
	gbifReuseWindow = 7 * 24 * time.Hour

	gbifWaitLimit = 3 * time.Hour
)

// notCollections are GBIF datasets of DNA sequences that declare their records
// as PRESERVED_SPECIMEN.
var notCollections = []string{
	"d8cd16ba-bb74-4420-821e-083f2bac17c2", // INSDC Sequences
	"393b8c26-e4e0-4dd0-a218-93fc074ebf4e", // INSDC Host Organism Sequences
}

type gbifPredicate struct {
	Type       string          `json:"type"`
	Key        string          `json:"key,omitempty"`
	Value      string          `json:"value,omitempty"`
	Values     []string        `json:"values,omitempty"`
	Predicate  *gbifPredicate  `json:"predicate,omitempty"`
	Predicates []gbifPredicate `json:"predicates,omitempty"`
}

// foreignSpecimens selects specimens collected in Brazil and published by
// institutions of other countries. Brazilian collections come from their IPTs.
func foreignSpecimens() gbifPredicate {
	return gbifPredicate{Type: "and", Predicates: []gbifPredicate{
		{Type: "equals", Key: "COUNTRY", Value: "BR"},
		{Type: "equals", Key: "BASIS_OF_RECORD", Value: "PRESERVED_SPECIMEN"},
		{Type: "not", Predicate: &gbifPredicate{Type: "equals", Key: "PUBLISHING_COUNTRY", Value: "BR"}},
		{Type: "not", Predicate: &gbifPredicate{Type: "in", Key: "DATASET_KEY", Values: notCollections}},
	}}
}

// GBIFDownload is an occurrence download prepared by GBIF.
type GBIFDownload struct {
	Key          string `json:"key"`
	DOI          string `json:"doi"`
	Status       string `json:"status"`
	DownloadLink string `json:"downloadLink"`
	TotalRecords int64  `json:"totalRecords"`
	Created      string `json:"created"`
	Request      struct {
		Format    string        `json:"format"`
		Predicate gbifPredicate `json:"predicate"`
	} `json:"request"`
}

// GBIFClient requests occurrence downloads, which GBIF builds asynchronously.
type GBIFClient struct {
	User, Password string

	api  string
	http *http.Client
	poll time.Duration
}

func NewGBIFClient(user, password string) *GBIFClient {
	return &GBIFClient{
		User: user, Password: password,
		api: gbifAPI, http: &http.Client{Timeout: syncTimeout}, poll: 30 * time.Second,
	}
}

// Request asks for the foreign-specimens download and returns its key without
// waiting for it. A recent identical download of the user is reused, so an
// interrupted run does not start over.
func (g *GBIFClient) Request(ctx context.Context) (string, error) {
	want := foreignSpecimens()

	var recent struct {
		Results []GBIFDownload `json:"results"`
	}
	body, err := g.call(ctx, http.MethodGet, "/occurrence/download/user/"+url.PathEscape(g.User)+"?limit=50", nil)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(body, &recent); err != nil {
		return "", fmt.Errorf("decode GBIF downloads: %w", err)
	}
	for _, d := range recent.Results {
		created, err := time.Parse(time.RFC3339, d.Created)
		if err != nil || time.Since(created) > gbifReuseWindow {
			continue
		}
		usable := d.Status == "PREPARING" || d.Status == "RUNNING" || d.Status == "SUCCEEDED"
		if usable && d.Request.Format == "DWCA" && reflect.DeepEqual(d.Request.Predicate, want) {
			return d.Key, nil
		}
	}

	payload, err := json.Marshal(map[string]any{
		"creator": g.User, "sendNotification": false, "format": "DWCA", "predicate": want,
	})
	if err != nil {
		return "", err
	}
	body, err = g.call(ctx, http.MethodPost, "/occurrence/download/request", payload)
	if err != nil {
		return "", err
	}
	key := strings.Trim(strings.TrimSpace(string(body)), `"`)
	if key == "" {
		return "", errors.New("GBIF não devolveu a chave do download")
	}
	return key, nil
}

// Wait blocks until the download is ready. onStatus receives each status seen.
func (g *GBIFClient) Wait(ctx context.Context, key string, onStatus func(string)) (GBIFDownload, error) {
	ctx, cancel := context.WithTimeout(ctx, gbifWaitLimit)
	defer cancel()

	failures := 0
	for {
		var d GBIFDownload
		body, err := g.call(ctx, http.MethodGet, "/occurrence/download/"+url.PathEscape(key), nil)
		if err == nil {
			err = json.Unmarshal(body, &d)
		}
		switch {
		case err != nil:
			// GBIF keeps building the download through a brief API failure.
			if failures++; failures > 5 {
				return d, err
			}
		case d.Status == "SUCCEEDED":
			return d, nil
		case d.Status == "PREPARING" || d.Status == "RUNNING" || d.Status == "SUSPENDED":
			failures = 0
			onStatus(d.Status)
		default:
			return d, fmt.Errorf("download %s terminou com status %s", key, d.Status)
		}

		select {
		case <-ctx.Done():
			return d, ctx.Err()
		case <-time.After(g.poll):
		}
	}
}

func (g *GBIFClient) call(ctx context.Context, method, path string, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, g.api+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(g.User, g.Password)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := g.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("GBIF recusou o login: confira GBIF_USER (nome de usuário, não o e-mail) e GBIF_PWD")
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("GBIF %s: %s", resp.Status, strings.TrimSpace(string(body[:min(len(body), 200)])))
	}
	return body, nil
}

// normalizeGBIFRecord adapts a record of a GBIF download to what the IPT
// sources provide, before type coercion.
func normalizeGBIFRecord(rec map[string]string) {
	// The predicate guarantees both values; GBIF writes them its own way.
	rec["basisOfRecord"] = "PreservedSpecimen"
	rec["country"] = "Brasil"
	if rec["decimalLatitude"] != "" {
		rec["geodeticDatum"] = "WGS84" // GBIF reprojects every coordinate
	}
	// occurrenceID is the primary key of the table, but many publishers use
	// plain local numbers, which would overwrite each other.
	if !isGlobalID(rec["occurrenceID"]) {
		rec["occurrenceID"] = "https://www.gbif.org/occurrence/" + rec["gbifID"]
	}
}

// isGlobalID reports whether an occurrenceID looks unique worldwide: a URI, a
// URN or a UUID.
func isGlobalID(id string) bool {
	id = strings.TrimSpace(id)
	return strings.Contains(id, ":") || (len(id) == 36 && strings.Count(id, "-") == 4)
}

// dropUncoerced removes values that did not fit their typed column. A single
// one would make DuckDB reject the whole batch.
func dropUncoerced(doc map[string]any, schema CollectionSchema) {
	for _, f := range schema.Fields {
		if _, isText := doc[f.Name].(string); isText && f.Type != ftString {
			delete(doc, f.Name)
		}
	}
}
