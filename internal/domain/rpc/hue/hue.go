// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package huerpc

type ConnectionSetRequest struct {
	UserID       string `json:"user_id"`
	RefreshToken string `json:"refresh_token"`
	AppKey       string `json:"app_key"`
}

type ConnectionClearRequest struct {
	UserID string `json:"user_id"`
}

type ConnectionStatusRequest struct {
	UserID string `json:"user_id"`
}

type ConnectionStatusReply struct {
	Present        bool   `json:"present"`
	NeedsReconnect bool   `json:"needs_reconnect,omitempty"`
	Error          string `json:"error,omitempty"`
}

type ConnectionMutateReply struct {
	Error string `json:"error,omitempty"`
}

type ConnectionRotateRequest struct {
	UserID    string `json:"user_id"`
	PrevToken string `json:"prev_token"`
	NewToken  string `json:"new_token"`
}

type ConnectionDeadRequest struct {
	UserID string `json:"user_id"`
	Token  string `json:"token"`
}

type ConnectionGetRequest struct {
	UserID string `json:"user_id"`
}

type ConnectionGetReply struct {
	RefreshToken string `json:"refresh_token,omitempty"`
	AppKey       string `json:"app_key,omitempty"`
	Error        string `json:"error,omitempty"`
}
