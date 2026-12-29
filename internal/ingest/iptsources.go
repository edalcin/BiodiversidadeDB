package ingest

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type IPTSource struct {
	Tipo        string
	Nome        string
	Repositorio string
	Kingdom     string
	Tag         string
	BaseURL     string
	URLGBIF     string // archive URL registered in GBIF; empty if not published there
}

// TaxonIDPrefix returns the prefix that makes the taxonIDs of a `taxa` source
// unique. Flora and Fauna number their taxa independently and share tens of
// thousands of IDs, so 12345 is stored as P12345 (flora) or A12345 (fauna).
func (s IPTSource) TaxonIDPrefix() string {
	switch {
	case strings.Contains(s.Kingdom, "Plantae"):
		return "P"
	case strings.Contains(s.Kingdom, "Animalia"):
		return "A"
	default:
		return s.Tag + ":"
	}
}

// DwCAURL returns the full DwC-A archive download URL for this source.
func (s IPTSource) DwCAURL() string {
	base := s.BaseURL
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base + "archive.do?r=" + s.Tag
}

// ResourceURL returns the IPT resource page URL for this source.
func (s IPTSource) ResourceURL() string {
	base := s.BaseURL
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base + "resource?r=" + s.Tag
}

func LoadIPTSources(csvPath string) ([]IPTSource, error) {
	csvPath = filepath.Clean(csvPath)
	f, err := os.Open(csvPath) // #nosec G304 -- path from operator .env config, not end-user input
	if err != nil {
		return nil, fmt.Errorf("open IPT sources CSV %q: %w", csvPath, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.TrimLeadingSpace = true

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	idx := make(map[string]int)
	for i, h := range headers {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	required := []string{"tipo", "nome", "repositorio", "kingdom", "tag", "url"}
	for _, col := range required {
		if _, ok := idx[col]; !ok {
			return nil, fmt.Errorf("CSV missing required column %q", col)
		}
	}

	var sources []IPTSource
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		// Stopping silently here would truncate the CSV on the next sync.
		if err != nil {
			return nil, fmt.Errorf("read IPT sources CSV %q: %w", csvPath, err)
		}
		if len(row) == 0 {
			continue
		}

		src := IPTSource{
			Tipo:        strings.TrimSpace(row[idx["tipo"]]),
			Nome:        strings.TrimSpace(row[idx["nome"]]),
			Repositorio: strings.TrimSpace(row[idx["repositorio"]]),
			Kingdom:     strings.TrimSpace(row[idx["kingdom"]]),
			Tag:         strings.TrimSpace(row[idx["tag"]]),
			BaseURL:     strings.TrimSpace(row[idx["url"]]),
		}

		if i, ok := idx["url_gbif"]; ok {
			src.URLGBIF = strings.TrimSpace(row[i])
		}

		if src.Tipo == "" || src.Tag == "" || src.BaseURL == "" {
			continue
		}

		sources = append(sources, src)
	}

	if len(sources) == 0 {
		return nil, fmt.Errorf("CSV %q contains no valid sources", csvPath)
	}

	return sources, nil
}

// WriteIPTSources replaces csvPath with sources, in order, using the same
// column layout LoadIPTSources reads. It writes to a temporary file first, so
// an interrupted run never leaves a partial CSV.
func WriteIPTSources(csvPath string, sources []IPTSource) error {
	tmp := csvPath + ".tmp"
	f, err := os.Create(tmp) // #nosec G304 -- path from operator .env config, not end-user input
	if err != nil {
		return fmt.Errorf("create IPT sources CSV %q: %w", tmp, err)
	}
	defer os.Remove(tmp) // no-op after a successful rename

	w := csv.NewWriter(f)
	rows := [][]string{{"tipo", "nome", "repositorio", "kingdom", "tag", "url", "url_gbif"}}
	for _, s := range sources {
		rows = append(rows, []string{s.Tipo, s.Nome, s.Repositorio, s.Kingdom, s.Tag, s.BaseURL, s.URLGBIF})
	}
	if err := w.WriteAll(rows); err != nil {
		f.Close()
		return fmt.Errorf("write IPT sources CSV: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close IPT sources CSV: %w", err)
	}
	return os.Rename(tmp, csvPath)
}
