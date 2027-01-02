// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package logger

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"ItsBagelBot/pkg/monitor"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const shortestName = 3

// Fields are public unless their key is listed here: log a person under one of these names or it is exported.
var privateNames = wordSet("account broadcaster channel chatter display email gifter ip login nick nickname opponent " +
	"owner player recipient redeemer remote requester user username uuid viewer actor by customer device reference")

var privateIDs = wordSet("clip message transaction")

var privateContent = wordSet("id account_created_at authorization body cookie credential credentials jwt password payload secret text token")

var requestText = wordSet("query track title artist trace.id span.id")

type privateCore struct {
	zapcore.Core
	names []string
}

func (c privateCore) With(fields []zap.Field) zapcore.Core {
	shown, names := c.publicFields(fields)
	return privateCore{c.Core.With(shown), names}
}

func (c privateCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return checked.AddCore(entry, c)
	}
	return checked
}

func (c privateCore) Write(entry zapcore.Entry, fields []zap.Field) error {
	shown, _ := c.publicFields(fields)
	return c.Core.Write(entry, monitor.LinkedFields(shown))
}

func privacy(production bool) zap.Option {
	return zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		safe := privateCore{Core: core}
		if !production {
			return safe
		}
		return zapcore.NewSamplerWithOptions(safe, time.Second, 100, 100)
	})
}

func (c privateCore) publicFields(fields []zap.Field) ([]zap.Field, []string) {
	names := slices.Clip(c.names)
	public := make([]zap.Field, 0, len(fields))
	for _, field := range fields {
		if !privateKey(field.Key) {
			public = append(public, field)
			continue
		}
		if len(field.String) >= shortestName {
			names = append(names, field.String)
		}
	}
	mask := newTextMask(names)
	shown := make([]zap.Field, 0, len(public)+1)
	for _, field := range public {
		shown = appendShown(shown, field, mask)
	}
	return shown, names
}

func privateKey(key string) bool {
	key = strings.ToLower(key)
	if privateContent[key] {
		return true
	}
	base, isID := strings.CutSuffix(key, "_id")
	base = strings.TrimSuffix(base, "_name")
	last := base[strings.LastIndexAny(base, "_.")+1:]
	if isID {
		return privateNames[last] || privateIDs[last]
	}
	return privateNames[last] || privateContent[last]
}

func appendShown(out []zap.Field, field zap.Field, mask textMask) []zap.Field {
	switch field.Type {
	case zapcore.StringType, zapcore.ByteStringType, zapcore.StringerType, zapcore.ArrayMarshalerType:
		return append(out, zap.String(field.Key, mask.value(field.Key, rendered(field))))
	case zapcore.ErrorType:
		err, _ := field.Interface.(error)
		return append(out, zap.String(field.Key, mask.value(field.Key, rendered(field))),
			zap.String(field.Key+"_class", monitor.ErrorClass(err)))
	case zapcore.ReflectType, zapcore.ObjectMarshalerType, zapcore.InlineMarshalerType, zapcore.BinaryType:
		return out
	}
	return append(out, field)
}

func rendered(field zap.Field) string {
	values := zapcore.NewMapObjectEncoder()
	field.AddTo(values)
	return fmt.Sprint(values.Fields[field.Key])
}

func wordSet(words string) map[string]bool {
	set := make(map[string]bool)
	for word := range strings.FieldsSeq(words) {
		set[word] = true
	}
	return set
}
