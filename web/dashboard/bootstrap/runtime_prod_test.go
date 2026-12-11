//go:build !dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestProductionBuildHasNoDevRuntime(t *testing.T) {
	builder := runtime.FuncForPC(reflect.ValueOf(buildServices).Pointer()).Name()
	if strings.Contains(builder, "devruntime") || !strings.HasSuffix(builder, "services.New") {
		t.Fatalf("production services builder = %q, want services.New", builder)
	}
	opts, patched := Options(), Options()
	applyRuntime(&patched)
	if reflect.ValueOf(opts.Register).Pointer() != reflect.ValueOf(patched.Register).Pointer() {
		t.Fatal("production applyRuntime replaced the session and cache registration")
	}
}
