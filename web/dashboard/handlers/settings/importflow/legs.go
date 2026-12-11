// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/importer/fossabot"
	"ItsBagelBot/pkg/importer/nightbot"
	"ItsBagelBot/pkg/importer/slcb"
	"ItsBagelBot/pkg/importer/streamelements"
	"ItsBagelBot/pkg/importer/wizebot"
)

const (
	maxDecodedFileBytes = 25 << 20
	slcbParseTimeout    = 30 * time.Second
)

type Leg func(ctx context.Context, req PreviewRequest) importer.Outcome

type Legs map[importer.Source]Leg

type fetcher struct {
	fetch func(ctx context.Context, credential string) ([]byte, error)
	parse func(data []byte) (importer.ParseResult, error)
}

func (f fetcher) leg(ctx context.Context, req PreviewRequest) importer.Outcome {
	return importer.FetchAndParse(func() ([]byte, error) { return f.fetch(ctx, req.Credential) }, f.parse)
}

func slcbLeg(ctx context.Context, req PreviewRequest) importer.Outcome {
	if req.FileB64 == "" {
		return importer.Refused(importer.CodeFileRequired, "upload your Chatbot.db file")
	}
	encoded := strings.TrimRight(req.FileB64, "=")
	if size := base64.RawStdEncoding.DecodedLen(len(encoded)); size > maxDecodedFileBytes {
		return importer.Refused(importer.CodeFileTooLarge, fmt.Sprintf("file is %d bytes; the limit is %d", size, maxDecodedFileBytes))
	}
	file, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return importer.Refused(importer.CodeFileDecodeFailed, err.Error())
	}
	ctx, cancel := context.WithTimeout(ctx, slcbParseTimeout)
	defer cancel()
	return importer.ParseLeg(func() (importer.ParseResult, error) { return slcb.Parse(ctx, file) })
}

func DefaultLegs() Legs {
	return Legs{
		importer.SourceStreamElements: fetcher{streamelements.Fetch, streamelements.Parse}.leg,
		importer.SourceFossabot:       fetcher{fossabot.Fetch, fossabot.Parse}.leg,
		importer.SourceNightbot:       fetcher{nightbot.Fetch, nightbot.Parse}.leg,
		importer.SourceWizebot:        fetcher{wizebot.Fetch, wizebot.Parse}.leg,
		importer.SourceStreamlabs:     slcbLeg,
	}
}
