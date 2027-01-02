// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/monitor"
)

const (
	MaxResponseBodyBytes = 16 << 20
	maxBodySnippetUnits  = 256
)

var httpClient = monitor.HTTPClient(0)

type CappedBodyError struct {
	Cap int
}

func (e *CappedBodyError) Error() string {
	return fmt.Sprintf("body exceeds %d bytes", e.Cap)
}

type TextRequest struct {
	URL     string
	Header  http.Header
	Timeout time.Duration
	Reason  func(error) string
}

type TextResponse struct {
	Body   string
	Status int
}

func GetText(ctx context.Context, req TextRequest) (TextResponse, error) {
	reason := req.Reason
	if reason == nil {
		reason = ReasonOf
	}
	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.URL, nil)
	if err != nil {
		return TextResponse{}, err
	}
	httpReq.Header = req.Header
	res, err := httpClient.Do(httpReq)
	if err != nil {
		return TextResponse{}, errors.New(reason(err))
	}
	defer res.Body.Close()
	body, err := ReadCappedText(res.Body, MaxResponseBodyBytes)
	if err != nil {
		return TextResponse{}, fmt.Errorf("reading response: %s", reason(err))
	}
	return TextResponse{Body: body, Status: res.StatusCode}, nil
}

func ReadCappedText(r io.Reader, limit int) (string, error) {
	body, err := utils.ReadCapped(r, int64(limit))
	if errors.Is(err, utils.ErrTooLarge) {
		return "", &CappedBodyError{Cap: limit}
	}
	if err != nil {
		return "", err
	}
	return DecodeLossy(body), nil
}

func Snippet(body string) string {
	if UTF16Len(body) > maxBodySnippetUnits {
		body = cutUTF16(body, maxBodySnippetUnits) + "…"
	}
	return strings.Join(FieldsJS(body), " ")
}

func cutUTF16(s string, units int) string {
	n := 0
	for i, r := range s {
		n++
		if r >= 0x10000 {
			n++
		}
		if n > units {
			return s[:i]
		}
	}
	return s
}

func ReasonOf(err error) string {
	if timedOut(err) {
		return "request timed out"
	}
	return err.Error()
}

func timedOut(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
