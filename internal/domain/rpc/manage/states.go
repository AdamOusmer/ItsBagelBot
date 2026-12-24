// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package manage

type SubState string

const (
	SubOK         SubState = "ok"
	SubPending    SubState = "pending"
	SubFailing    SubState = "failing"
	SubRevoked    SubState = "revoked"
	SubChatBanned SubState = "chat_banned"
)

func (s SubState) Known() bool {
	switch s {
	case SubOK, SubPending, SubFailing, SubRevoked, SubChatBanned:
		return true
	}
	return false
}

func (s SubState) Unhealthy() bool { return s == SubFailing || s == SubPending }

type ChattersCode string

const (
	ChattersInactive       ChattersCode = "inactive"
	ChattersInvalid        ChattersCode = "invalid"
	ChattersExpired        ChattersCode = "expired"
	ChattersRepeatedCursor ChattersCode = "repeated_cursor"
	ChattersAuthorization  ChattersCode = "authorization"
	ChattersRateLimited    ChattersCode = "rate_limited"
	ChattersUnavailable    ChattersCode = "unavailable"
)
