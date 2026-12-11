// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

type Outcome struct {
	Result  *ParseResult
	Refusal *PreviewResponse
}

func Refused(code, message string) Outcome {
	return Outcome{Refusal: &PreviewResponse{
		Stats:       Stats{},
		Diagnostics: []Diagnostic{ErrDiag(-1, code, message)},
		Error:       message,
	}}
}

func ParseLeg(parse func() (ParseResult, error)) Outcome {
	parsed, err := parse()
	if err != nil {
		return Refused(CodeParseFailed, err.Error())
	}
	return Outcome{Result: &ParseResult{
		Manifest:    parsed.Manifest,
		Diagnostics: append([]Diagnostic{}, parsed.Diagnostics...),
	}}
}

func FetchAndParse(fetch func() ([]byte, error), parse func([]byte) (ParseResult, error)) Outcome {
	fetched, err := fetch()
	if err != nil {
		return Refused(CodeFetchFailed, err.Error())
	}
	return ParseLeg(func() (ParseResult, error) { return parse(fetched) })
}
