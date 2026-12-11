// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"errors"
	"fmt"
	"strconv"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

type wbRow struct {
	aliases  string
	text     string
	cost     string
	permHTML string
	typ      string
	sound    bool
}

type wbEnvelope struct {
	rows      []wbRow
	malformed int
}

const (
	colAliases = iota
	colID
	colText
	colCost
	colPerm
	colType
	colSound
)

const minColumns = colType + 1

func cell(row []any, index int) string {
	switch v := row[index].(type) {
	case string:
		return v
	case codec.Number:
		f, _ := strconv.ParseFloat(string(v), 64)
		return importer.JSNumber(f)
	}
	return ""
}

func flag(row []any, index int) bool {
	if index >= len(row) {
		return false
	}
	switch v := row[index].(type) {
	case codec.Number:
		f, _ := strconv.ParseFloat(string(v), 64)
		return f != 0
	case bool:
		return v
	case string:
		return v == "1"
	}
	return false
}

func readRow(raw any) (wbRow, bool) {
	row, ok := raw.([]any)
	if !ok || len(row) < minColumns {
		return wbRow{}, false
	}
	return wbRow{
		aliases:  cell(row, colAliases),
		text:     cell(row, colText),
		cost:     cell(row, colCost),
		permHTML: cell(row, colPerm),
		typ:      cell(row, colType),
		sound:    flag(row, colSound),
	}, true
}

func decodeJSON(data []byte) (any, error) {
	doc, err := importer.DecodeJSON(data)
	if err != nil {
		return nil, fmt.Errorf("importer/wizebot: the command list is not JSON: %s", err)
	}
	return doc, nil
}

func listOf(doc any) ([]any, error) {
	if list, ok := doc.([]any); ok {
		return list, nil
	}
	obj, _ := doc.(map[string]any)
	if data, ok := obj["data"].([]any); ok {
		return data, nil
	}
	return nil, errors.New(`importer/wizebot: not a Wizebot command list: expected a "data" array of command rows`)
}

func decodeEnvelope(data []byte) (wbEnvelope, error) {
	doc, err := decodeJSON(data)
	if err != nil {
		return wbEnvelope{}, err
	}
	list, err := listOf(doc)
	if err != nil {
		return wbEnvelope{}, err
	}
	var env wbEnvelope
	for _, raw := range list {
		if row, ok := readRow(raw); ok {
			env.rows = append(env.rows, row)
		} else {
			env.malformed++
		}
	}
	if len(env.rows) == 0 {
		return wbEnvelope{}, errors.New("importer/wizebot: this Wizebot streaming website published no custom commands")
	}
	return env, nil
}
