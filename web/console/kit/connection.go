// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"encoding/json"
	"slices"
	"time"

	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/domain/rpc/manage"
)

type SubState = manage.SubState

const (
	SubOK                  = manage.SubOK
	SubPending             = manage.SubPending
	SubFailing             = manage.SubFailing
	SubRevoked             = manage.SubRevoked
	SubChatBanned          = manage.SubChatBanned
	SubUnenrolled SubState = "unenrolled"
	SubUnknown    SubState = "unknown"
)

type ConnKind string

const (
	ConnDormant        ConnKind = "dormant"
	ConnTimedOut       ConnKind = "timed_out"
	ConnRecovering     ConnKind = "recovering"
	ConnUnavailable    ConnKind = "unavailable"
	ConnAuthRequired   ConnKind = "auth_required"
	ConnReauthRequired ConnKind = "reauth_required"
	ConnBotBanned      ConnKind = "bot_banned"
	ConnDisabled       ConnKind = "disabled"
	ConnConnecting     ConnKind = "connecting"
	ConnOnline         ConnKind = "online"
	ConnDegraded       ConnKind = "degraded"
	ConnSubUnknown     ConnKind = "sub_unknown"
)

type Tri struct{ Known, Value bool }

func Known(value bool) Tri { return Tri{Known: true, Value: value} }

func (t Tri) MarshalJSON() ([]byte, error) {
	if !t.Known {
		return []byte(`"unknown"`), nil
	}
	return json.Marshal(t.Value)
}

type ConnSignals struct {
	Lifecycle         *lifecycle.State `json:"lifecycle,omitempty"`
	LifecycleRevision *int64           `json:"lifecycleRevision,omitempty"`
	AccountCreatedAt  *int64           `json:"accountCreatedAt,omitempty"`
	Grant             Tri              `json:"grant"`
	Active            Tri              `json:"active"`
	Status            string           `json:"status"`
	Sub               SubState         `json:"sub"`
}

type ConnUI struct {
	Kind                ConnKind `json:"kind"`
	Live                bool     `json:"live"`
	CanManage           bool     `json:"canManage"`
	ShowEnable          bool     `json:"showEnable"`
	ShowConnect         bool     `json:"showConnect"`
	CanRetry            bool     `json:"canRetry"`
	VerifyRepair        bool     `json:"verifyRepair"`
	RetainedBan         bool     `json:"retainedBan"`
	GrantNeedsReconnect bool     `json:"grantNeedsReconnect"`
	TimeoutUntil        string   `json:"timeoutUntil,omitempty"`
	AutomaticRecovery   bool     `json:"automaticRecovery"`
}

var (
	manageable  = []ConnKind{ConnOnline, ConnDormant, ConnSubUnknown}
	connectable = []ConnKind{ConnAuthRequired, ConnReauthRequired}
	enableable  = []ConnKind{ConnDisabled}
	retryable   = []ConnKind{ConnUnavailable, ConnSubUnknown}
	repairable  = []ConnKind{ConnBotBanned, ConnDegraded, ConnTimedOut}
)

func connUI(kind ConnKind) ConnUI {
	return ConnUI{
		Kind:         kind,
		Live:         kind == ConnOnline,
		CanManage:    slices.Contains(manageable, kind),
		ShowEnable:   slices.Contains(enableable, kind),
		ShowConnect:  slices.Contains(connectable, kind),
		CanRetry:     slices.Contains(retryable, kind),
		VerifyRepair: slices.Contains(repairable, kind),
	}
}

func blockedKind(sub SubState) (ConnKind, bool) {
	switch sub {
	case SubRevoked:
		return ConnReauthRequired, true
	case SubChatBanned:
		return ConnBotBanned, true
	}
	return "", false
}

func activeKind(sub SubState) ConnKind {
	switch sub {
	case SubOK:
		return ConnOnline
	case SubFailing:
		return ConnDegraded
	case SubPending, SubUnenrolled:
		return ConnConnecting
	}
	return ConnSubUnknown
}

func legacyConnectionUI(s ConnSignals) ConnUI {
	switch {
	case s.Sub == SubChatBanned:
		return connUI(ConnBotBanned)
	case !s.Grant.Known || !s.Active.Known:
		return connUI(ConnUnavailable)
	case !s.Grant.Value:
		return connUI(ConnAuthRequired)
	}
	if blocked, ok := blockedKind(s.Sub); ok {
		return connUI(blocked)
	}
	if !s.Active.Value {
		return connUI(ConnDisabled)
	}
	return connUI(activeKind(s.Sub))
}

func disabledLifecycleUI(l *lifecycle.State) ConnUI {
	ui := connUI(ConnDisabled)
	ui.ShowEnable = true
	ui.RetainedBan = l.ChatRestriction == lifecycle.RestrictionBanned
	ui.GrantNeedsReconnect = l.GrantHealth == lifecycle.GrantMissing
	return ui
}

func restrictionUI(l *lifecycle.State) (ConnUI, bool) {
	switch l.ChatRestriction {
	case lifecycle.RestrictionBanned:
		ui := connUI(ConnBotBanned)
		ui.GrantNeedsReconnect = l.GrantHealth == lifecycle.GrantMissing
		ui.AutomaticRecovery = l.ControlListenersHealthy
		return ui, true
	case lifecycle.RestrictionTimeout:
		ui := connUI(ConnTimedOut)
		ui.TimeoutUntil = l.TimeoutUntil.Format(time.RFC3339Nano)
		return ui, true
	}
	return ConnUI{}, false
}

func transitionUI(l *lifecycle.State) (ConnUI, bool) {
	switch l.RuntimeState {
	case lifecycle.Recovering:
		return connUI(ConnRecovering), true
	case lifecycle.Degraded:
		return connUI(ConnDegraded), true
	case lifecycle.Dormant:
		return connUI(ConnDormant), true
	}
	return ConnUI{}, false
}

func activeLifecycleUI(s ConnSignals) ConnUI {
	sub := s.Sub
	if sub == SubChatBanned || sub == SubRevoked {
		sub = SubUnknown
	}
	return connUI(activeKind(sub))
}

func settledLifecycleUI(s ConnSignals, l *lifecycle.State) ConnUI {
	switch {
	case l.GrantHealth == lifecycle.GrantMissing:
		return connUI(ConnReauthRequired)
	case l.RuntimeState == lifecycle.Blocked:
		return connUI(ConnDegraded)
	case l.RuntimeState == lifecycle.Active:
		return activeLifecycleUI(s)
	}
	return legacyConnectionUI(s)
}

func lifecycleConnectionUI(s ConnSignals, l *lifecycle.State) ConnUI {
	if !l.DesiredEnabled {
		return disabledLifecycleUI(l)
	}
	if ui, ok := restrictionUI(l); ok {
		return ui
	}
	if ui, ok := transitionUI(l); ok {
		return ui
	}
	return settledLifecycleUI(s, l)
}

func ConnectionUI(s ConnSignals) ConnUI {
	switch {
	case s.Lifecycle == nil:
		return legacyConnectionUI(s)
	case s.Lifecycle.Version != 1:
		return connUI(ConnUnavailable)
	}
	return lifecycleConnectionUI(s, s.Lifecycle)
}
