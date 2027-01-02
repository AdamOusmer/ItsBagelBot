// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commandsrpc

func (r DashboardRequest) Requested() string { return r.UserID }

func (r SetActiveRequest) Requested() string { return r.UserID }

func (r MoveRequest) Requested() string { return r.UserID }
func (r ModuleMove) Requested() string  { return r.UserID }
