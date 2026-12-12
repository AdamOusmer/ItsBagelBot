// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import "strings"

type Perm string

const (
	PermEveryone    Perm = "everyone"
	PermSub         Perm = "sub"
	PermVIP         Perm = "vip"
	PermMod         Perm = "mod"
	PermLeadMod     Perm = "lead_mod"
	PermBroadcaster Perm = "broadcaster"
)

var perms = []Perm{PermEveryone, PermSub, PermVIP, PermMod, PermLeadMod, PermBroadcaster}

func Perms() []Perm { return append([]Perm(nil), perms...) }

type FieldType string

const (
	FieldText     FieldType = "text"
	FieldTextarea FieldType = "textarea"
	FieldNumber   FieldType = "number"
	FieldSelect   FieldType = "select"
	FieldToggle   FieldType = "toggle"
	FieldTimezone FieldType = "timezone"
)

type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Field struct {
	Key          string        `json:"key"`
	Label        string        `json:"label"`
	Type         FieldType     `json:"type"`
	Placeholder  string        `json:"placeholder,omitempty"`
	Help         string        `json:"help,omitempty"`
	Options      []FieldOption `json:"options,omitempty"`
	Hidden       bool          `json:"hidden,omitempty"`
	FollowsLevel bool          `json:"followsLevel,omitempty"`
	DefaultOn    bool          `json:"defaultOn,omitempty"`
	Requires     string        `json:"requires,omitempty"`
}

type ReplyToken struct {
	Name    string `json:"name"`
	Sample  string `json:"sample"`
	HintKey string `json:"hintKey,omitempty"`
}

type Reply struct {
	Key            string       `json:"key"`
	Label          string       `json:"label"`
	Group          string       `json:"group,omitempty"`
	Tagline        string       `json:"tagline"`
	Event          string       `json:"event"`
	MessageKey     string       `json:"messageKey"`
	EnableKey      string       `json:"enableKey,omitempty"`
	VoiceAlert     string       `json:"voiceAlert,omitempty"`
	DefaultOff     bool         `json:"defaultOff,omitempty"`
	DefaultMessage string       `json:"defaultMessage"`
	Command        string       `json:"command,omitempty"`
	PreviewArgs    string       `json:"previewArgs,omitempty"`
	Tokens         []ReplyToken `json:"tokens,omitempty"`
}

type CommandInfo struct {
	Trigger     string   `json:"trigger"`
	Summary     string   `json:"summary"`
	Perm        Perm     `json:"perm,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	PermKey     string   `json:"permKey,omitempty"`
	EnableKey   string   `json:"enableKey,omitempty"`
	PreviewArgs string   `json:"previewArgs,omitempty"`
	Preview     string   `json:"preview,omitempty"`
}

type ModuleDef struct {
	ID               string        `json:"id"`
	Label            string        `json:"label"`
	Tagline          string        `json:"tagline"`
	Description      string        `json:"description"`
	Category         string        `json:"category"`
	DefaultEnabled   bool          `json:"defaultEnabled"`
	NotToggleable    bool          `json:"-"`
	Hidden           bool          `json:"hidden,omitempty"`
	Section          bool          `json:"section,omitempty"`
	Beta             bool          `json:"beta,omitempty"`
	Replies          []Reply       `json:"replies"`
	Commands         []CommandInfo `json:"commands,omitempty"`
	Settings         []Field       `json:"settings,omitempty"`
	Parent           string        `json:"parent,omitempty"`
	Href             string        `json:"href,omitempty"`
	DelegateSections []string      `json:"delegateSections,omitempty"`
}

func (d ModuleDef) Toggleable() bool { return !d.NotToggleable }

func (d ModuleDef) Delegates() []string {
	if len(d.DelegateSections) == 0 {
		return []string{"modules"}
	}
	return d.DelegateSections
}

func (d ModuleDef) BetaLocked(premium bool) bool { return d.Beta && !premium }

func (d ModuleDef) Indexable() bool { return !d.Hidden && d.Parent == "" && !d.Section }

type BuiltinCommand struct {
	ID              string       `json:"id"`
	Label           string       `json:"label"`
	Summary         string       `json:"summary"`
	Description     string       `json:"description"`
	Usage           []string     `json:"usage"`
	Preview         string       `json:"preview"`
	PreviewArgs     string       `json:"previewArgs,omitempty"`
	DefaultActive   bool         `json:"defaultActive"`
	DefaultPerm     Perm         `json:"defaultPerm"`
	DefaultCooldown int          `json:"defaultCooldown"`
	LiveOnly        bool         `json:"liveOnly"`
	Editable        bool         `json:"editable,omitempty"`
	ReplyKey        string       `json:"replyKey,omitempty"`
	Tokens          []ReplyToken `json:"tokens,omitempty"`
	Aliases         []string     `json:"aliases,omitempty"`
	Premium         bool         `json:"premium,omitempty"`
	Yields          bool         `json:"yields,omitempty"`
	SettingsHref    string       `json:"settingsHref,omitempty"`
}

func ReplyTokens(names []string, samples map[string]string, hintNamespace string) []ReplyToken {
	out := make([]ReplyToken, len(names))
	for i, name := range names {
		out[i] = ReplyToken{Name: name, Sample: samples[name]}
		if hintNamespace != "" {
			out[i].HintKey = "replyVars." + hintNamespace + "." + strings.ReplaceAll(name, ".", "_") + ".hint"
		}
	}
	return out
}
