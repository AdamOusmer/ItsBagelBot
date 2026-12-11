// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"bytes"
	"errors"
	"math"
	"strconv"

	"ItsBagelBot/pkg/codec"
)

type Row = map[string]any

const maxTruncated = 1 << 53

func AsStr(v any) string {
	s, _ := v.(string)
	return s
}

func AsNum(v any) (float64, bool) {
	n, ok := v.(codec.Number)
	if !ok {
		return 0, false
	}
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func NumOrZero(v any) float64 {
	f, _ := AsNum(v)
	return f
}

func ClampTrunc(f float64) int {
	return int(math.Max(-maxTruncated, math.Min(maxTruncated, math.Trunc(f))))
}

func TruncInt(v any) int {
	return ClampTrunc(NumOrZero(v))
}

func AsObj(v any) (Row, bool) {
	r, ok := v.(map[string]any)
	return r, ok
}

func StrList(v any) []string {
	var out []string
	list, _ := v.([]any)
	for _, e := range list {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func ObjectRows(list []any) []Row {
	var out []Row
	for _, v := range list {
		if r, ok := AsObj(v); ok {
			out = append(out, r)
		}
	}
	return out
}

func RowsOf(doc Row, key string) []Row {
	node := doc[key]
	if list, ok := node.([]any); ok {
		return ObjectRows(list)
	}
	nested, _ := AsObj(node)
	list, _ := nested[key].([]any)
	return ObjectRows(list)
}

func DecodeJSON(data []byte) (any, error) {
	text := []byte(DecodeLossy(data))
	dec := codec.NewDecoder(bytes.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if !codec.Valid(text) {
		return nil, errors.New("unexpected data after top-level value")
	}
	return v, nil
}
