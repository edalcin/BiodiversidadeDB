// Command dataVis reads the DuckDB file (read-only) and writes the aggregated
// data used by the pages in this directory. Run from the repository root:
//
//	go run ./dataVis
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	_ "github.com/marcboeker/go-duckdb/v2"

	"biodiversidade-online/internal/config"
)

func main() {
	cfgPath := flag.String("config", ".env", "caminho para o arquivo .env")
	out := flag.String("out", filepath.Join("dataVis", "dados"), "diretório dos arquivos gerados")
	flag.Parse()

	if err := run(*cfgPath, *out); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(cfgPath, out string) error {
	cfg, err := config.Load(cfgPath, false)
	if err != nil {
		return err
	}
	db, err := sql.Open("duckdb", cfg.DBPath+"?access_mode=READ_ONLY")
	if err != nil {
		return fmt.Errorf("abrir %q: %w", cfg.DBPath, err)
	}
	defer db.Close()
	// The temporary views belong to one connection.
	db.SetMaxOpenConns(1)

	ctx := context.Background()
	for _, stmt := range resumoViews {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("criar visão temporária: %w", err)
		}
	}

	data := make(map[string][]map[string]any, len(resumoQueries))
	for name, query := range resumoQueries {
		start := time.Now()
		rows, err := queryRows(ctx, db, query)
		if err != nil {
			return fmt.Errorf("consulta %q: %w", name, err)
		}
		data[name] = rows
		fmt.Printf("%-14s %5d linhas  %6.1fs\n", name, len(rows), time.Since(start).Seconds())
	}
	return writeJS(filepath.Join(out, "resumo.js"), "RESUMO", data)
}

// writeJS stores data as a script, not as JSON: browsers block fetch() on
// file://, and the pages must open without a server.
func writeJS(path, variable string, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf("// Gerado por `go run ./dataVis`. Não editar.\nwindow.%s = %s;\n", variable, body)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s (%d KB)\n", path, len(content)/1024)
	return nil
}

func queryRows(ctx context.Context, db *sql.DB, query string) ([]map[string]any, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(cols))
		targets := make([]any, len(cols))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			// DuckDB sums are HUGEINT; every total here fits in int64.
			if n, ok := values[i].(*big.Int); ok {
				values[i] = n.Int64()
			}
			row[col] = values[i]
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
