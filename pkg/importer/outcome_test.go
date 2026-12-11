// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"ItsBagelBot/pkg/importer"
)

func okParse([]byte) (importer.ParseResult, error) {
	return importer.ParseResult{
		Manifest:    importer.Manifest{Commands: manyCommands(1)},
		Diagnostics: []importer.Diagnostic{importer.WarnDiag(-1, "x", "y")},
	}, nil
}

func TestFetchAndParse(t *testing.T) {
	cases := []struct {
		name     string
		fetch    func() ([]byte, error)
		parse    func([]byte) (importer.ParseResult, error)
		wantCode string
		wantMsg  string
	}{
		{"success", func() ([]byte, error) { return []byte("{}"), nil }, okParse, "", ""},
		{"fetch error", func() ([]byte, error) { return nil, errors.New("boom") }, okParse, importer.CodeFetchFailed, "boom"},
		{"parse error", func() ([]byte, error) { return nil, nil }, func([]byte) (importer.ParseResult, error) {
			return importer.ParseResult{}, errors.New("bad json")
		}, importer.CodeParseFailed, "bad json"},
	}
	for _, c := range cases {
		out := importer.FetchAndParse(c.fetch, c.parse)
		if !fetchOutcomeMatches(out, c.wantCode, c.wantMsg) {
			t.Errorf("%s: %+v", c.name, out)
		}
	}
}

func fetchOutcomeMatches(out importer.Outcome, wantCode, wantMsg string) bool {
	if wantCode == "" {
		return out.Refusal == nil && out.Result != nil && len(out.Result.Diagnostics) == 1
	}
	r := out.Refusal
	if r == nil || len(r.Diagnostics) != 1 {
		return false
	}
	return r.Error == wantMsg && r.Diagnostics[0].Code == wantCode
}

func TestRefused(t *testing.T) {
	r := importer.Refused(importer.CodeFileRequired, "upload your Chatbot.db file").Refusal
	want := importer.ErrDiag(-1, "file_required", "upload your Chatbot.db file")
	if !refusalIs(r, want) {
		t.Errorf("Refused = %+v", r)
	}
}

func refusalIs(r *importer.PreviewResponse, want importer.Diagnostic) bool {
	if r == nil || r.Stats != (importer.Stats{}) {
		return false
	}
	return r.Error == want.Message && r.Diagnostics[0] == want
}

func TestReadCappedText(t *testing.T) {
	cases := []struct {
		name    string
		body    []byte
		limit   int
		want    string
		wantErr string
	}{
		{"within cap", []byte("hello"), 5, "hello", ""},
		{"over cap", []byte("hello!"), 5, "", "body exceeds 5 bytes"},
		{"bom stripped", append([]byte{0xef, 0xbb, 0xbf}, "hi"...), 10, "hi", ""},
		{"truncated sequence is one replacement", []byte{'a', 0xe2, 0x82, 'b'}, 10, "a�b", ""},
		{"stray continuation each replaced", []byte{0x80, 0x80}, 10, "��", ""},
	}
	for _, c := range cases {
		got, err := importer.ReadCappedText(bytes.NewReader(c.body), c.limit)
		if c.wantErr != "" {
			var capped *importer.CappedBodyError
			if !errors.As(err, &capped) || err.Error() != c.wantErr {
				t.Errorf("%s: err = %v", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v", c.name, got, err)
		}
	}
}

func TestReasonOf(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{context.DeadlineExceeded, "request timed out"},
		{errors.New("connection refused"), "connection refused"},
		{io.ErrUnexpectedEOF, "unexpected EOF"},
	}
	for _, c := range cases {
		if got := importer.ReasonOf(c.err); got != c.want {
			t.Errorf("ReasonOf(%v) = %q, want %q", c.err, got, c.want)
		}
	}
	if strings.Contains(importer.ReasonOf(errors.New("x")), "timed") {
		t.Error("plain error reported as timeout")
	}
}
