// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	sqlite3 "github.com/mattn/go-sqlite3"

	"ItsBagelBot/pkg/importer"
)

const (
	sqliteMagic   = "SQLite format 3\x00"
	byteOrderMark = "\xef\xbb\xbf"
)

const (
	maxScanRows      = 20000
	maxScanBytes     = 64 << 20
	maxCellLen       = 4096
	maxBlobCellBytes = 3 * maxCellLen
	maxSchemaEntries = 10000
	maxSchemaColumns = 4096
	maxSafeInteger   = 1<<53 - 1
	sqliteCellBytes  = 1 << 20
	sqliteExprDepth  = 100
)

var (
	commandTableCandidates = []string{"commands", "command"}
	timerTableCandidates   = []string{"timers", "timer"}
	quoteTableCandidates   = []string{"quotes", "quote"}
)

type database struct {
	db   *sql.DB
	conn *sql.Conn
}

func hasSQLiteMagic(raw []byte) bool {
	return bytes.HasPrefix(raw, []byte(sqliteMagic))
}

func jsError(err error) string {
	return "Error: " + err.Error()
}

var hardeningPragmas = []string{
	"PRAGMA trusted_schema = OFF",
	"PRAGMA cell_size_check = ON",
	"PRAGMA query_only = ON",
}

var runtimeLimits = []struct{ id, value int }{
	{sqlite3.SQLITE_LIMIT_LENGTH, sqliteCellBytes},
	{sqlite3.SQLITE_LIMIT_EXPR_DEPTH, sqliteExprDepth},
}

func openDatabase(ctx context.Context, raw []byte) (*database, error) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return nil, openFailure(err)
	}
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		db.Close()
		return nil, openFailure(err)
	}
	err = conn.Raw(func(driverConn any) error {
		c := driverConn.(*sqlite3.SQLiteConn)
		for _, limit := range runtimeLimits {
			c.SetLimit(limit.id, limit.value)
		}
		return c.Deserialize(raw, "")
	})
	for i := 0; err == nil && i < len(hardeningPragmas); i++ {
		_, err = conn.ExecContext(ctx, hardeningPragmas[i])
	}
	if err != nil {
		conn.Close()
		db.Close()
		return nil, openFailure(err)
	}
	return &database{db: db, conn: conn}, nil
}

func openFailure(err error) error {
	return errors.New("streamlabsdesktop: opening database read-only: " + jsError(err))
}

func (d *database) close() {
	d.conn.Close()
	d.db.Close()
}

func (d *database) readSchema(ctx context.Context) (map[string]string, error) {
	tables, err := d.listTables(ctx)
	if err != nil {
		return nil, errors.New("streamlabsdesktop: reading schema: " + jsError(err))
	}
	return tables, nil
}

func (d *database) listTables(ctx context.Context) (map[string]string, error) {
	rows, err := d.conn.QueryContext(ctx, `SELECT COALESCE(name, 'null'), COALESCE(sql, '') FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			return nil, err
		}
		if strings.HasPrefix(name, "sqlite_") || isVirtualDDL(ddl) {
			continue
		}
		out[importer.LowerJS(name)] = name
		if len(out) >= maxSchemaEntries {
			break
		}
	}
	return out, rows.Err()
}

func isVirtualDDL(ddl string) bool {
	return strings.HasPrefix(strings.ToUpper(importer.TrimJS(ddl)), "CREATE VIRTUAL TABLE")
}

type ident string

func findTable(tables map[string]string, candidates []string) ident {
	for _, c := range candidates {
		if real, ok := tables[importer.LowerJS(c)]; ok {
			return ident(real)
		}
	}
	return ""
}

type row map[string]string

func (r row) first(candidates []string) (string, bool) {
	for _, c := range candidates {
		if v, ok := r[importer.LowerJS(c)]; ok && importer.TrimJS(v) != "" {
			return v, true
		}
	}
	return "", false
}

func (r row) valueOf(candidates []string) string {
	for _, c := range candidates {
		if v, ok := r[importer.LowerJS(c)]; ok {
			return v
		}
	}
	return ""
}

func quoteIdent(name ident) string {
	return `"` + strings.ReplaceAll(string(name), `"`, `""`) + `"`
}

type scanStop int

const (
	scanComplete scanStop = iota
	scanRowCap
	scanByteCap
)

func (d *database) wantedColumns(ctx context.Context, table ident, candidates []string) ([]string, error) {
	rows, err := d.conn.QueryContext(ctx, "PRAGMA table_xinfo("+quoteIdent(table)+")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byKey, err := schemaNames(rows, candidates)
	if err != nil {
		return nil, err
	}
	var columns []string
	for _, c := range candidates {
		if name, ok := byKey[importer.LowerJS(c)]; ok {
			columns = append(columns, name)
			delete(byKey, importer.LowerJS(c))
		}
	}
	return columns, nil
}

func schemaNames(rows *sql.Rows, candidates []string) (map[string]string, error) {
	wanted := map[string]bool{}
	for _, c := range candidates {
		wanted[importer.LowerJS(c)] = true
	}
	byKey := map[string]string{}
	for seen := 0; rows.Next() && seen < maxSchemaColumns; seen++ {
		var cid, typ, notNull, dflt, pk, hidden any
		var name string
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk, &hidden); err != nil {
			return nil, err
		}
		if key := importer.LowerJS(name); wanted[key] {
			byKey[key] = name
		}
	}
	return byKey, rows.Err()
}

func cellExpr(column ident) string {
	col := "+" + quoteIdent(column)
	return "CASE typeof(" + col + ") WHEN 'blob' THEN substr(" + col + ",1," + strconv.Itoa(maxBlobCellBytes) +
		") WHEN 'text' THEN substr(" + col + ",1," + strconv.Itoa(maxCellLen) + ") ELSE " + col + " END"
}

func boundedSelect(table ident, columns []string) string {
	exprs := make([]string, len(columns))
	for i, c := range columns {
		exprs[i] = cellExpr(ident(c))
	}
	return "SELECT " + strings.Join(exprs, ", ") + " FROM " + quoteIdent(table) + " LIMIT " + strconv.Itoa(maxScanRows+1)
}

func (d *database) selectAll(ctx context.Context, table ident, candidates []string) ([]row, scanStop, error) {
	columns, err := d.wantedColumns(ctx, table, candidates)
	if err != nil || len(columns) == 0 {
		return nil, scanComplete, err
	}
	rows, err := d.conn.QueryContext(ctx, boundedSelect(table, columns))
	if err != nil {
		return nil, scanComplete, err
	}
	defer rows.Close()

	var out []row
	budget := maxScanBytes
	for rows.Next() {
		cells, size, err := scanRow(rows, columns)
		if err != nil {
			return nil, scanComplete, err
		}
		if len(out) == maxScanRows {
			return out, scanRowCap, nil
		}
		if budget -= size; budget < 0 {
			return out, scanByteCap, nil
		}
		out = append(out, cells)
	}
	return out, scanComplete, rows.Err()
}

func scanRow(rows *sql.Rows, columns []string) (row, int, error) {
	values := make([]any, len(columns))
	dests := make([]any, len(columns))
	for i := range values {
		dests[i] = &values[i]
	}
	if err := rows.Scan(dests...); err != nil {
		return nil, 0, err
	}
	cells := make(row, len(columns))
	size := 0
	for i, c := range columns {
		cell := cellString(values[i])
		size += len(cell)
		cells[importer.LowerJS(c)] = cell
	}
	return cells, size, nil
}

func cellString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []byte:
		return truncateCell(importer.DecodeLossy(x))
	case string:
		if utf8.ValidString(x) && !strings.HasPrefix(x, byteOrderMark) {
			return truncateCell(x)
		}
		return truncateCell(importer.DecodeLossy([]byte(x)))
	case int64:
		return importer.JSNumber(float64(x))
	case float64:
		return importer.JSNumber(x)
	}
	return ""
}

func truncateCell(s string) string {
	if len(s) <= maxCellLen {
		return s
	}
	units := utf16.Encode([]rune(s))
	if len(units) <= maxCellLen {
		return s
	}
	return string(utf16.Decode(units[:maxCellLen]))
}

var decimalIntRe = regexp.MustCompile(`^[+-]?[0-9]+$`)

func parseDecimalInt(s string) (int, bool) {
	if !decimalIntRe.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	if n > maxSafeInteger || n < -maxSafeInteger {
		return 0, false
	}
	return int(n), true
}
