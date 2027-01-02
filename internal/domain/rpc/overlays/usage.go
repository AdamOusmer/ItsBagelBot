// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlaysrpc

type UsageSection string

const (
	SectionSystem UsageSection = "system"
	SectionCustom UsageSection = "custom"
	SectionTTS    UsageSection = "tts"
)

func UsageSections() []UsageSection {
	return []UsageSection{SectionSystem, SectionCustom, SectionTTS}
}

type UsageKind string

const (
	UsagePowered UsageKind = "powered"
	UsageSongs   UsageKind = "songqueue"
	UsageMCSR    UsageKind = "mcsr"
	UsageChatbox UsageKind = "chatbox"
	UsagePet     UsageKind = "pet"
	UsageCustom  UsageKind = "custom"
	UsageTTS     UsageKind = "tts"
)

func UsageKinds() []UsageKind {
	return []UsageKind{UsagePowered, UsageSongs, UsageMCSR, UsageChatbox, UsagePet, UsageCustom, UsageTTS}
}

type UsageVariant string

const NoVariant UsageVariant = "-"

type Usage struct {
	Section UsageSection `json:"section"`
	Kind    UsageKind    `json:"kind"`
	Variant UsageVariant `json:"variant"`
}

func (u Usage) Dims() []string {
	return []string{string(u.Section), string(u.Kind), string(u.Variant)}
}

const (
	UsageSubject = "overlays.usage"
	UsageQueue   = "overlays-usage"
)

type UsageEvent string

const (
	UsageOpened UsageEvent = "opened"
	UsageActive UsageEvent = "active"
	UsageClosed UsageEvent = "closed"
	UsageShown  UsageEvent = "shown"
)

type UsageNotice struct {
	Event  UsageEvent `json:"event"`
	UserID uint64     `json:"user_id"`
	Usage
	Seconds int64 `json:"seconds"`
}
