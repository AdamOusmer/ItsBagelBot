// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"fmt"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/importer/nightbot"
)

const (
	codeManifestSourceNote     = "manifest_source_note"
	codePermissionAdjusted     = "command_permission_adjusted"
	codeScriptDependent        = "command_script_dependent"
	codeCommandDisabledImport  = "command_disabled_imported"
	codeQuoteDateUnparsed      = "quote_date_unparsed"
	codeCountRemapped          = "command_count_remapped"
	codePositionalLowerLost    = "command_positional_lower_lost"
	codePositionalNumericLost  = "command_positional_numeric_lost"
	countRemappedMessage       = "response uses \"$count\", imported as {count}: it now counts this command’s own runs from zero, not the running total it showed in SLCB"
	countInTimerMessage        = "response uses \"$count\", which counts uses of a specific command; timers have no command to count, left as literal text"
	readapiRefusedMessage      = "\"$readapi(...)\" is missing its URL, or has no command to attach a definition to; left as literal text"
	readapiNoDefinitionMessage = "\"$readapi(...)\" could not be synthesized into a fetch definition; left as literal text"
)

func emitSpan(concept importer.Concept) string {
	span, _ := importer.Emit(concept, nil)
	return span
}

var simpleParams = map[string]string{
	"username":     emitSpan(importer.ConceptUser),
	"userid":       emitSpan(importer.ConceptUserID),
	"targetname":   emitSpan(importer.ConceptTouser),
	"tousername":   emitSpan(importer.ConceptTouser),
	"touser":       emitSpan(importer.ConceptTouser),
	"target":       emitSpan(importer.ConceptTouser),
	"mychannel":    emitSpan(importer.ConceptChannel),
	"msg":          emitSpan(importer.ConceptArgs),
	"dummyormsg":   emitSpan(importer.ConceptArgs),
	"argl":         emitSpan(importer.ConceptArgs),
	"randusername": emitSpan(importer.ConceptRandomViewer),
	"points":       emitSpan(importer.ConceptPoints),
	"currencyname": emitSpan(importer.ConceptPointsName),
}

var externalParams = map[string]bool{
	"readline":         true,
	"readrandline":     true,
	"readspecificline": true,
	"savetofile":       true,
	"overwritefile":    true,
}

type fetchSlotSink interface {
	Acquire(url string) (string, bool)
}

type translation struct {
	text     string
	diags    []importer.Diagnostic
	external bool
}

type scanState struct {
	text      string
	parenEnds map[int]int
	cmdName   string
	res       translation
	out       strings.Builder
	pos       int
	seenWarns map[string]struct{}
	sink      fetchSlotSink
}

type paramCursor struct {
	name string
	next int
}

type paramHandler func(s *scanState, cursor paramCursor) int

func (s *scanState) warnOnce(code, message string) {
	key := code + "|" + message
	if _, seen := s.seenWarns[key]; seen {
		return
	}
	s.seenWarns[key] = struct{}{}
	s.res.diags = append(s.res.diags, importer.WarnDiag(-1, code, message))
}

func translateVariables(text, cmdName string, sink fetchSlotSink) translation {
	s := &scanState{
		text:      text,
		parenEnds: paramText(text).parenEnds(),
		cmdName:   cmdName,
		seenWarns: map[string]struct{}{},
		sink:      sink,
	}
	for i := 0; i < len(text); {
		if text[i] != '$' {
			s.out.WriteByte(text[i])
			i++
			continue
		}
		cursor := paramText(text).scanIdent(i + 1)
		if cursor.name == "" {
			s.out.WriteByte('$')
			i++
			continue
		}
		s.pos = i
		i = dispatchParam(s, cursor)
	}
	s.res.text = s.out.String()
	return s.res
}

var paramHandlers = map[string]paramHandler{
	"count":      countParam,
	"checkcount": checkCountParam,
	"randnum":    randnumParam,
	"desc":       descParam,
	"countdown":  countdownParam(importer.ConceptCountdown),
	"countup":    countdownParam(importer.ConceptCountup),
	"readapi":    readapiParam,
}

func dispatchParam(s *scanState, cursor paramCursor) int {
	if simple, ok := simpleParams[cursor.name]; ok {
		s.out.WriteString(simple)
		return cursor.next
	}
	if handler, ok := paramHandlers[cursor.name]; ok {
		return handler(s, cursor)
	}
	if slotName(cursor.name).isArgs() {
		return argsSlotParam(s, cursor)
	}
	if externalParams[cursor.name] {
		return externalParam(s, cursor)
	}
	return unknownParam(s, cursor)
}

func counterSpan(name string) (string, bool) {
	norm := importer.NormalizeName(name)
	if norm == "" {
		return "", false
	}
	return importer.Emit(importer.ConceptCounter, &norm)
}

func countParam(s *scanState, cursor paramCursor) int {
	if s.cmdName != "" {
		s.out.WriteString(emitSpan(importer.ConceptCount))
		s.warnOnce(codeCountRemapped, countRemappedMessage)
		return cursor.next
	}
	s.out.WriteString("$count")
	s.warnOnce(importer.CodeVariableUnmapped, countInTimerMessage)
	return cursor.next
}

func checkCountParam(s *scanState, cursor paramCursor) int {
	arg, ok := parenArg(s, cursor)
	if !ok || importer.TrimJS(arg) == "" {
		s.out.WriteString("$checkcount")
		s.warnOnce(importer.CodeVariableUnmapped, "\"$checkcount(...)\" is missing its argument; left as literal text")
		return cursor.next
	}
	span, ok := counterSpan(arg)
	if !ok {
		s.out.WriteString("$checkcount")
		s.warnOnce(importer.CodeVariableUnmapped, "\"$checkcount(...)\" names a counter this bot cannot spell; left as literal text")
		return cursor.next
	}
	s.out.WriteString(span)
	return skipParens(s, cursor)
}

func countdownParam(concept importer.Concept) paramHandler {
	name := string(concept)
	return func(s *scanState, cursor paramCursor) int {
		arg, ok := parenArg(s, cursor)
		if !ok || importer.TrimJS(arg) == "" {
			s.out.WriteString("$" + name)
			s.warnOnce(importer.CodeVariableUnmapped, "\"$"+name+"(...)\" is missing its date argument; left as literal text")
			return cursor.next
		}
		end := skipParens(s, cursor)
		span, ok := countdownSpan(concept, arg)
		if !ok {
			s.out.WriteString(s.text[s.pos:end])
			s.warnOnce(importer.CodeVariableUnmapped, "response uses $"+name+"("+importer.Quote(arg)+"), whose date this bot could not read; left as literal text")
			return end
		}
		s.out.WriteString(span)
		return end
	}
}

func countdownSpan(concept importer.Concept, arg string) (string, bool) {
	normalized, ok := importer.NormalizeInstant(arg)
	if !ok {
		return "", false
	}
	return importer.Emit(concept, &normalized)
}

func refuseReadapi(s *scanState, cursor paramCursor) int {
	s.out.WriteString("$readapi")
	s.warnOnce(importer.CodeVariableUnmapped, readapiRefusedMessage)
	return cursor.next
}

func readapiArg(s *scanState, cursor paramCursor) (string, bool) {
	if s.sink == nil {
		return "", false
	}
	arg, ok := parenArg(s, cursor)
	trimmed := importer.TrimJS(arg)
	return trimmed, ok && trimmed != ""
}

func readapiParam(s *scanState, cursor paramCursor) int {
	arg, ok := readapiArg(s, cursor)
	if !ok {
		return refuseReadapi(s, cursor)
	}
	end := skipParens(s, cursor)
	parsed, ok := nightbot.ParseFetchArgs(arg)
	if !ok {
		s.out.WriteString(s.text[s.pos:end])
		s.warnOnce(importer.CodeVariableUnmapped, "response uses $readapi("+importer.Quote(arg)+"), whose URL this bot cannot use; left as literal text")
		return end
	}
	span, ok := urlfetchSpan(s.sink, parsed.URL)
	if !ok {
		s.out.WriteString(s.text[s.pos:end])
		s.warnOnce(importer.CodeVariableUnmapped, readapiNoDefinitionMessage)
		return end
	}
	s.out.WriteString(span)
	return end
}

func urlfetchSpan(sink fetchSlotSink, url string) (string, bool) {
	key, ok := sink.Acquire(url)
	if !ok {
		return "", false
	}
	return importer.Emit(importer.ConceptUrlfetch, &key)
}

func randnumParam(s *scanState, cursor paramCursor) int {
	endSpan, ok := s.parenEnds[cursor.next]
	if !ok {
		s.out.WriteString("$randnum")
		s.warnOnce(importer.CodeVariableUnmapped, "\"$randnum\" is missing its (min,max) arguments; left as literal text")
		return cursor.next
	}
	if target, ok := randnumTarget(s.text[cursor.next:endSpan]); ok {
		s.out.WriteString(target)
		return endSpan
	}
	literal := s.text[s.pos:endSpan]
	s.out.WriteString(literal)
	s.warnOnce(importer.CodeVariableUnmapped, "response uses "+importer.Quote(literal)+", whose range is not two numbers; left as literal text")
	return endSpan
}

func argsSlotParam(s *scanState, cursor paramCursor) int {
	name := cursor.name
	n := slotName(name).index()
	lowered := strings.HasPrefix(name, "argl")
	span, ok := positionalSpan(n, lowered)
	if !ok {
		s.out.WriteString("$" + name)
		s.warnOnce(importer.CodeVariableUnmapped, "response uses $"+name+", past the "+strconv.Itoa(importer.PositionalMax)+"-word limit this bot's positional words read; left as literal text")
		return cursor.next
	}
	s.out.WriteString(span)
	if lowered {
		s.warnOnce(codePositionalLowerLost, "response uses $"+name+", imported as "+span+": SLCB lower-cased this argument, this bot's positional words do not")
	}
	if strings.HasPrefix(name, "num") {
		s.warnOnce(codePositionalNumericLost, "response uses $"+name+", imported as "+span+": SLCB only filled this in when the word was a number, this bot's positional words fill in whatever word is there")
	}
	return cursor.next
}

func positionalSpan(n int, lowered bool) (string, bool) {
	if lowered {
		return importer.Slice(&n, nil, nil)
	}
	return importer.Positional(n, nil)
}

func externalParam(s *scanState, cursor paramCursor) int {
	s.res.external = true
	s.out.WriteString("$" + cursor.name)
	endSpan, ok := s.parenEnds[cursor.next]
	if !ok {
		return cursor.next
	}
	s.out.WriteString(s.text[cursor.next:endSpan])
	return endSpan
}

func descParam(s *scanState, cursor paramCursor) int {
	endSpan, ok := s.parenEnds[cursor.next]
	if !ok {
		s.out.WriteString("$desc")
		return cursor.next
	}
	if importer.TrimJS(s.out.String()) == "" {
		return paramText(s.text).skipDirectiveBreak(endSpan)
	}
	s.out.WriteString("$desc" + s.text[cursor.next:endSpan])
	return endSpan
}

type paramText string

type slotName string

func (t paramText) skipDirectiveBreak(at int) int {
	if strings.HasPrefix(string(t[at:]), "\n") {
		return at + 1
	}
	if strings.HasPrefix(string(t[at:]), "\r\n") {
		return at + 2
	}
	return at
}

func unknownParam(s *scanState, cursor paramCursor) int {
	s.out.WriteString("$" + cursor.name)
	endSpan, ok := s.parenEnds[cursor.next]
	if ok {
		s.out.WriteString(s.text[cursor.next:endSpan])
	}
	s.warnOnce(importer.CodeVariableUnmapped, "response uses $"+cursor.name+", which has no equivalent here; left as literal text")
	if ok {
		return endSpan
	}
	return cursor.next
}

func (t paramText) scanIdent(start int) paramCursor {
	if start >= len(t) || !isIdentLead(t[start]) {
		return paramCursor{next: start}
	}
	end := start + 1
	for end < len(t) && isIdentChar(t[end]) {
		end++
	}
	return paramCursor{name: string(t[start:end]), next: end}
}

func isIdentLead(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentChar(c byte) bool {
	return isIdentLead(c) || (c >= '0' && c <= '9')
}

func parenArg(s *scanState, cursor paramCursor) (string, bool) {
	end, ok := s.parenEnds[cursor.next]
	if !ok || end <= cursor.next+2 {
		return "", false
	}
	return s.text[cursor.next+1 : end-1], true
}

func skipParens(s *scanState, cursor paramCursor) int {
	if end, ok := s.parenEnds[cursor.next]; ok {
		return end
	}
	return cursor.next
}

func (t paramText) parenEnds() map[int]int {
	ends := map[int]int{}
	var opens []int
	for i := 0; i < len(t); i++ {
		switch t[i] {
		case '(':
			opens = append(opens, i)
		case ')':
			if len(opens) > 0 {
				ends[opens[len(opens)-1]] = i + 1
				opens = opens[:len(opens)-1]
			}
		}
	}
	return ends
}

func randnumTarget(span string) (string, bool) {
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(span, "("), ")"), ",")
	bounds := make([]int, len(parts))
	for i, part := range parts {
		bound, ok := parseDecimalInt(importer.TrimJS(part))
		if !ok {
			return "", false
		}
		bounds[i] = bound
	}
	switch len(bounds) {
	case 1:
		return randomRange(fmt.Sprintf("1-%d", bounds[0]))
	case 2:
		return randomRange(fmt.Sprintf("%d-%d", min(bounds[0], bounds[1]), max(bounds[0], bounds[1])))
	}
	return "", false
}

func randomRange(bounds string) (string, bool) {
	return importer.Emit(importer.ConceptRandom, &bounds)
}

func (n slotName) isArgs() bool {
	name := string(n)
	if strings.HasPrefix(name, "argl") {
		return len(name) >= 5
	}
	return (strings.HasPrefix(name, "arg") || strings.HasPrefix(name, "num")) && len(name) >= 4
}

func (name slotName) index() int {
	end := len(name)
	start := end
	for start > 0 && name[start-1] >= '0' && name[start-1] <= '9' {
		start--
	}
	if start == end || start == 0 {
		return 0
	}
	n, err := strconv.Atoi(string(name[start:end]))
	if err != nil {
		return importer.PositionalMax + 1
	}
	return n
}
