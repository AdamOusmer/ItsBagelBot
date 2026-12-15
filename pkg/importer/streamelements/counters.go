// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

type CounterRow struct {
	Source string `json:"source"`
	Login  string `json:"login"`
	Value  string `json:"value"`
}

type counterRecord struct {
	Counter string           `json:"counter"`
	Name    string           `json:"name"`
	Value   codec.RawMessage `json:"value"`
	Count   codec.RawMessage `json:"count"`
}

func (r counterRecord) amount() string {
	raw := r.Value
	if len(raw) == 0 {
		raw = r.Count
	}
	return strings.Trim(string(raw), `"`)
}

var (
	checkinKey = regexp.MustCompile(`^(?:(.+)[-_.:]check[-_]?ins?|check[-_]?ins?[-_.:](.+))$`)
	checkinRow = regexp.MustCompile(`(?im)^[ \t]*([a-z0-9_]+_checkin)[\s\x{a0}]+([0-9]+)(?:[\s\x{a0}]+create[ \t]+command(?:[ \t]+[+−-])*)?[ \t\r]*$`)
)

type counterPattern struct {
	prefix, suffix string
	custom         bool
}

func (p counterPattern) login(source counterLine) string {
	key := validate.NormalizeLogin(string(source))
	if p.custom {
		login := strings.TrimSuffix(strings.TrimPrefix(key, p.prefix), p.suffix)
		if p.prefix+login+p.suffix == key {
			return login
		}
		return ""
	}
	if match := checkinKey.FindStringSubmatch(key); match != nil {
		return cmp.Or(match[1], match[2])
	}
	return ""
}

type CounterSource struct {
	Input, Pattern, Credential string
}

func (s CounterSource) Read(ctx context.Context) ([]CounterRow, error) {
	rows, err := s.parse()
	if err != nil || s.Credential == "" {
		return rows, err
	}
	return rows, s.fetch(ctx, rows)
}

func parseCounterPattern(raw string) (counterPattern, error) {
	pattern := strings.ToLower(strings.TrimSpace(raw))
	if pattern == "" {
		return counterPattern{}, nil
	}
	var result counterPattern
	offset := 0
	for _, token := range tmpl.Lex(pattern) {
		if token.Kind == tmpl.KindLiteral {
			offset += len(token.Text)
			continue
		}
		if token.Raw != "{user}" || result.custom {
			return counterPattern{}, errors.New("invalid counter pattern")
		}
		result = counterPattern{prefix: pattern[:offset], suffix: pattern[offset+len(token.Raw):], custom: true}
	}
	if !result.custom {
		return counterPattern{}, errors.New("invalid counter pattern")
	}
	return result, nil
}

func (s CounterSource) parse() ([]CounterRow, error) {
	p, err := parseCounterPattern(s.Pattern)
	if err != nil {
		return nil, err
	}
	input := strings.TrimSpace(strings.TrimPrefix(s.Input, "\ufeff"))
	if input == "" {
		return []CounterRow{}, nil
	}
	if input[0] == '[' || input[0] == '{' {
		return p.jsonCounters([]byte(input))
	}
	input = checkinRow.ReplaceAllString(input, "$1,$2")
	return p.textCounters(strings.Split(input, "\n")), nil
}

func (p counterPattern) jsonCounters(input []byte) ([]CounterRow, error) {
	var doc struct {
		Counters []counterRecord `json:"counters"`
	}
	if input[0] == '[' {
		input = append(append([]byte(`{"counters":`), input...), '}')
	}
	if err := codec.Unmarshal(input, &doc); err != nil {
		return nil, err
	}
	rows := make([]CounterRow, 0, len(doc.Counters))
	for _, record := range doc.Counters {
		source := cmp.Or(record.Counter, record.Name)
		rows = append(rows, CounterRow{Source: source, Login: p.login(counterLine(source)), Value: record.amount()})
	}
	return rows, nil
}

type counterLine string

func (line counterLine) columns() []string {
	text := string(line)
	index := strings.IndexAny(text, ",\t;")
	if index < 0 {
		return strings.Fields(text)
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = rune(text[index])
	parts, err := reader.Read()
	if err != nil {
		return nil
	}
	return parts
}

func (p counterPattern) textCounters(lines []string) []CounterRow {
	var rows []CounterRow
	var header columnKind
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := counterLine(line).columns()
		if kind := counterHeader(parts); len(rows) == 0 && kind != "" {
			header = kind
			continue
		}
		rows = append(rows, p.textCounter(counterLine(line), parts))
	}
	if !p.custom {
		inferViewerColumn(rows, header)
	}
	return rows
}

type columnKind string

func counterHeader(parts []string) columnKind {
	if len(parts) != 2 {
		return ""
	}
	column := strings.ToLower(strings.TrimSpace(parts[0]))
	value := strings.ToLower(strings.TrimSpace(parts[1]))
	if !slices.Contains([]string{"value", "count", "checkins"}, value) {
		return ""
	}
	switch column {
	case "username", "viewer", "login":
		return "viewer"
	case "name", "counter":
		return "counter"
	}
	return ""
}

func (p counterPattern) textCounter(line counterLine, parts []string) CounterRow {
	if len(parts) == 0 || len(parts) > 2 {
		return CounterRow{Source: string(line)}
	}
	source := strings.TrimSpace(parts[0])
	row := CounterRow{Source: source, Login: p.login(counterLine(source))}
	if len(parts) == 2 {
		row.Value = strings.TrimSpace(parts[1])
	}
	return row
}

func inferViewerColumn(rows []CounterRow, header columnKind) {
	plain := header == "viewer"
	if header == "" {
		plain = !slices.ContainsFunc(rows, func(r CounterRow) bool { return r.Login != "" })
	}
	for i, r := range rows {
		if r.Value == "" {
			continue
		}
		if plain || strings.HasPrefix(r.Source, "@") {
			rows[i].Login = validate.NormalizeLogin(r.Source)
		}
	}
}

func (s CounterSource) fetch(ctx context.Context, rows []CounterRow) error {
	client, id, err := channelClient(ctx, s.Credential)
	if err != nil {
		return err
	}
	base := apiPath("/kappa/v2/bot/" + url.PathEscape(id) + "/counters/")
	values := make(map[string]string)
	for i, row := range rows {
		if validate.Login(row.Login) != nil {
			continue
		}
		if value, ok := values[row.Source]; ok {
			rows[i].Value = value
			continue
		}
		value, err := client.counterValue(ctx, base, row.Source)
		if err != nil {
			return err
		}
		rows[i].Value = value
		values[row.Source] = value
	}
	return nil
}

func (client kappaClient) counterValue(ctx context.Context, base apiPath, source string) (string, error) {
	raw, err := client.get(ctx, base+apiPath(url.PathEscape(source)))
	if err != nil {
		return "", errors.New("counter lookup failed")
	}
	var record counterRecord
	if err := codec.Unmarshal(raw, &record); err != nil {
		return "", err
	}
	if name := cmp.Or(record.Counter, record.Name); name != "" && !strings.EqualFold(name, source) {
		return "", errors.New("unexpected counter name")
	}
	return record.amount(), nil
}
