// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package huerpc

func (r ConnectionSetRequest) Requested() string    { return r.UserID }
func (r ConnectionClearRequest) Requested() string  { return r.UserID }
func (r ConnectionStatusRequest) Requested() string { return r.UserID }
func (r ConnectionRotateRequest) Requested() string { return r.UserID }
func (r ConnectionDeadRequest) Requested() string   { return r.UserID }
func (r ConnectionGetRequest) Requested() string    { return r.UserID }

func (r *ConnectionMutateReply) Failed(message string) { r.Error = message }
func (r *ConnectionStatusReply) Failed(message string) { r.Error = message }
func (r *ConnectionGetReply) Failed(message string)    { r.Error = message }
