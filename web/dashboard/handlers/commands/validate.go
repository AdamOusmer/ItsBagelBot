// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"

	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/tmpl"
)

const (
	commandNameMax  = 64
	responseMax     = 500
	responseMaxLine = 5
	cooldownMax     = 86400
	urlFetchCap     = 3
	counterNameMax  = 64
)

var (
	lineBreak   = regexp.MustCompile(`\r\n|\r|\n`)
	controlChar = regexp.MustCompile(`[\x00-\x1f]`)
	digits      = regexp.MustCompile(`^[0-9]+$`)
)

type (
	problem      string
	fieldName    string
	responseText string
)

type fieldError struct {
	Field   fieldName
	Message problem
}

type fieldErrors []fieldError

func (e fieldErrors) Map() map[string]string {
	out := make(map[string]string, len(e))
	for _, item := range e {
		out[string(item.Field)] = string(item.Message)
	}
	return out
}

func (e fieldErrors) First() string {
	if len(e) == 0 {
		return ""
	}
	return string(e[0].Message)
}

func (e fieldErrors) with(field fieldName, message problem) fieldErrors {
	if message == "" {
		return e
	}
	return append(e, fieldError{Field: field, Message: message})
}

func hasSpace(s string) bool { return strings.IndexFunc(s, unicode.IsSpace) >= 0 }

func normName(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), "!")))
}

func responseLines(response responseText) []string {
	var lines []string
	for _, line := range lineBreak.Split(string(response), -1) {
		if line = strings.TrimRight(line, " \t"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func normalizeCommandResponse(response responseText) string {
	return strings.Join(responseLines(response), "\n")
}

type nameCheck struct{ value, what string }

func nameProblem(c nameCheck) problem {
	switch {
	case c.value == "":
		return problem(c.what + " is required.")
	case importer.UTF16Len(c.value) > commandNameMax:
		return problem(fmt.Sprintf("%s must be at most %d characters.", c.what, commandNameMax))
	case hasSpace(c.value):
		return problem(c.what + " cannot contain spaces.")
	case strings.Contains(c.value, "!"):
		return problem(c.what + ` only carries the "!" in chat. Leave it out here.`)
	}
	return ""
}

func (f commandFields) aliasesProblem() problem {
	seen := map[string]bool{f.name: true}
	for _, a := range f.aliases {
		if msg := nameProblem(nameCheck{value: a, what: `Alternate name "` + a + `"`}); msg != "" {
			return msg
		}
		if a == f.name {
			return problem(`"` + a + `" is already the command's own name.`)
		}
		if seen[a] {
			return problem(`"` + a + `" is listed twice.`)
		}
		seen[a] = true
	}
	return ""
}

func fetchDefKey(tok tmpl.Token) string {
	if !tok.HasPayload {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tok.Payload), "!")))
}

func urlFetchNames(response responseText) []string {
	var names []string
	seen := map[string]bool{}
	if !tmpl.HasBrace(string(response)) {
		return nil
	}
	for _, tok := range tmpl.Lex(string(response)) {
		if tok.Kind != tmpl.KindVar || tok.Name != "urlfetch" {
			continue
		}
		if name := fetchDefKey(tok); name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

func longLine(lines []string) bool {
	for _, line := range lines {
		if importer.UTF16Len(line) > responseMax {
			return true
		}
	}
	return false
}

func controlLine(lines []string) bool {
	for _, line := range lines {
		if controlChar.MatchString(line) {
			return true
		}
	}
	return false
}

func (f commandFields) responseProblem() problem {
	response := responseText(f.response)
	lines := responseLines(response)
	switch {
	case len(lines) == 0:
		return "Response is required."
	case len(lines) > responseMaxLine:
		return problem(fmt.Sprintf("Response can be at most %d lines. Each line is sent as its own chat message.", responseMaxLine))
	case longLine(lines):
		return problem(fmt.Sprintf("Each line must be at most %d characters.", responseMax))
	case controlLine(lines):
		return "Response cannot contain control characters."
	case len(urlFetchNames(response)) > urlFetchCap:
		return problem(fmt.Sprintf("A response can reference at most %d different fetched values ({urlfetch:…}).", urlFetchCap))
	}
	return ""
}

func cooldownProblem(cooldown float64) problem {
	if !(cooldown >= 0 && cooldown <= cooldownMax) {
		return problem(fmt.Sprintf("Cooldown must be between 0 and %d seconds.", cooldownMax))
	}
	if cooldown != math.Trunc(cooldown) {
		return "Cooldown must be a whole number of seconds."
	}
	return ""
}

func (f commandFields) bumpCounterProblem() problem {
	stripped := strings.TrimPrefix(f.bumpCounter, "!")
	switch {
	case stripped == "":
		return ""
	case importer.UTF16Len(stripped) > counterNameMax:
		return problem(fmt.Sprintf("Counter name must be at most %d characters.", counterNameMax))
	case hasSpace(stripped):
		return "Counter name cannot contain spaces."
	case strings.Contains(stripped, ":"):
		return `Counter name cannot contain ":".`
	}
	return ""
}

type commandFields struct {
	name          string
	aliases       []string
	response      string
	cooldown      float64
	userCooldown  float64
	allowedUserID string
	bumpCounter   string
}

func (f commandFields) allowedUserProblem() problem {
	if f.allowedUserID != "" && !digits.MatchString(f.allowedUserID) {
		return "User restriction must be a numeric Twitch user id."
	}
	return ""
}

func validateCommand(f commandFields) fieldErrors {
	return fieldErrors{}.
		with("name", nameProblem(nameCheck{value: f.name, what: "Command name"})).
		with("aliases", f.aliasesProblem()).
		with("response", f.responseProblem()).
		with("cooldown", cooldownProblem(f.cooldown)).
		with("user_cooldown", cooldownProblem(f.userCooldown)).
		with("allowed_user_id", f.allowedUserProblem()).
		with("bump_counter", f.bumpCounterProblem())
}
