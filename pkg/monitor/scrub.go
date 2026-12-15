// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package monitor

import (
	"context"
	"errors"
	"fmt"

	"github.com/newrelic/go-agent/v3/newrelic"
)

func ScrubError(err error) error {
	if err == nil {
		return nil
	}
	return newrelic.Error{Message: ErrorClass(err), Class: fmt.Sprintf("%T", err)}
}

func ErrorClass(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	}
	return fmt.Sprintf("%T", err)
}

func NoticeError(txn *newrelic.Transaction, err error) {
	if txn != nil && err != nil {
		txn.NoticeError(ScrubError(err))
	}
}

func SpanAttributeExcludes() []string {
	return []string{"request.*", "response.*", newrelic.SpanAttributeHTTPURL}
}
