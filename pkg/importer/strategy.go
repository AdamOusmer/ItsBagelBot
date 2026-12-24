// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"net/http"
	"regexp"
	"slices"
)

type Strategy struct {
	ID        Source
	Label     string
	Available bool
}

func Strategies() []Strategy {
	return []Strategy{
		{SourceStreamElements, "StreamElements", true},
		{SourceFossabot, "Fossabot", true},
		{SourceMoobot, "Moobot", true},
		{SourceNightbot, "Nightbot", true},
		{SourceStreamlabs, "StreamLabs Chatbot", true},
		{SourceWizebot, "Wizebot", true},
	}
}

func IsSource(v string) bool {
	return slices.Contains(Sources(), Source(v))
}

const (
	maxCredentialLen = 4096
	maxHandleLen     = 64
)

var (
	jwtShape            = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
	fossabotHandleShape = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	wizebotHandleShape  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,24}$`)
)

type SourceInput struct {
	Credential  string
	FileB64     string
	PreManifest *Manifest
}

type Refusal struct {
	Status int
	Error  string
}

func refuse(message string) *Refusal {
	return &Refusal{Status: http.StatusBadRequest, Error: message}
}

func AcceptInput(src Source, in SourceInput) *Refusal {
	switch src {
	case SourceStreamElements:
		return screened(in, "Paste your StreamElements JWT first.", credentialShapeRefusal)
	case SourceFossabot:
		return fossabotHandleRefusal(in.Credential)
	case SourceMoobot, SourceStreamlabs:
		return screened(in, "Choose a file to upload.", credentialShapeRefusal)
	case SourceWizebot:
		return screened(in, "Enter your Wizebot channel name first.", wizebotHandleRefusal)
	}
	return nil
}

func screened(in SourceInput, missing string, shape func(string) *Refusal) *Refusal {
	if r := missingAnyInput(in, missing); r != nil {
		return r
	}
	return shape(in.Credential)
}

func missingAnyInput(in SourceInput, message string) *Refusal {
	if in.PreManifest != nil {
		return nil
	}
	if in.Credential != "" || in.FileB64 != "" {
		return nil
	}
	return refuse(message)
}

func credentialShapeRefusal(credential string) *Refusal {
	if credential == "" {
		return nil
	}
	if len(credential) <= maxCredentialLen && jwtShape.MatchString(credential) {
		return nil
	}
	return refuse("That does not look like a StreamElements JWT. Copy the whole token: three segments separated by dots, no spaces.")
}

func fossabotHandleRefusal(credential string) *Refusal {
	handle := TrimJS(credential)
	if handle == "" {
		return refuse("Enter your Fossabot channel name first.")
	}
	if UTF16Len(handle) <= maxHandleLen && fossabotHandleShape.MatchString(handle) {
		return nil
	}
	return refuse("That does not look like a Fossabot channel name.")
}

func wizebotHandleRefusal(credential string) *Refusal {
	if wizebotHandleShape.MatchString(TrimJS(credential)) {
		return nil
	}
	return refuse("That does not look like a Wizebot channel name.")
}
