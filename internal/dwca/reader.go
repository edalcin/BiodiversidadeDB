package dwca

import (
	"archive/zip"
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// Record maps DwC term URIs to string values.
type Record map[string]string

type rowReader interface {
	Read() ([]string, error)
}

// plainReader splits lines on the delimiter with no quoting, for files that
// declare fieldsEnclosedBy="". Reading those as CSV would make a field that
// starts with a quote swallow the records after it.
type plainReader struct {
	s   *bufio.Scanner
	sep string
}

// maxLineBytes bounds one record, so a corrupt archive cannot exhaust memory.
const maxLineBytes = 64 << 20

func (p *plainReader) Read() ([]string, error) {
	if !p.s.Scan() {
		if err := p.s.Err(); err != nil {
			return nil, err
		}
		return nil, io.EOF
	}
	return strings.Split(p.s.Text(), p.sep), nil
}

type Reader struct {
	zr        *zip.ReadCloser
	rc        io.ReadCloser
	rows      rowReader
	indexTerm map[int]string // column index → DwC term
	idIndex   int
	done      bool
}

func newReader(zr *zip.ReadCloser, f *zip.File, fields []Field, idIndex int, sep string, enclosedBy *string, skipLines int) (*Reader, error) {
	rc, err := f.Open()
	if err != nil {
		zr.Close()
		return nil, fmt.Errorf("open data file: %w", err)
	}

	delimiter := '\t'
	if sep != "" && sep != `\t` {
		runes := []rune(sep)
		if len(runes) > 0 {
			delimiter = runes[0]
		}
	}

	var rows rowReader
	if enclosedBy != nil && *enclosedBy == "" {
		s := bufio.NewScanner(rc)
		s.Buffer(make([]byte, 1<<20), maxLineBytes)
		rows = &plainReader{s: s, sep: string(delimiter)}
	} else {
		cr := csv.NewReader(rc)
		cr.Comma = delimiter
		cr.LazyQuotes = true
		cr.FieldsPerRecord = -1
		rows = cr
	}

	// Skip header lines
	for i := 0; i < skipLines; i++ {
		if _, err := rows.Read(); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	indexTerm := make(map[int]string, len(fields))
	for _, f := range fields {
		// Extract short term name from URI
		term := f.Term
		if idx := strings.LastIndex(term, "/"); idx >= 0 {
			term = term[idx+1:]
		}
		indexTerm[f.Index] = term
	}

	return &Reader{
		zr:        zr,
		rc:        rc,
		rows:      rows,
		indexTerm: indexTerm,
		idIndex:   idIndex,
	}, nil
}

func (r *Reader) Read() (Record, error) {
	if r.done {
		return nil, io.EOF
	}

	row, err := r.rows.Read()
	if err != nil {
		r.done = true
		return nil, err
	}

	rec := make(Record, len(row))
	for i, val := range row {
		if term, ok := r.indexTerm[i]; ok {
			rec[term] = val
		}
	}

	// Ensure ID field is included under "id" key if not already mapped
	if r.idIndex >= 0 && r.idIndex < len(row) {
		if _, hasID := rec["id"]; !hasID {
			if _, hasTerm := r.indexTerm[r.idIndex]; !hasTerm {
				rec["id"] = row[r.idIndex]
			}
		}
	}

	return rec, nil
}

func (r *Reader) Close() error {
	r.rc.Close()
	return r.zr.Close()
}
