// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cookies

import "time"

const (
	Year     = 365 * 24 * time.Hour
	StateTTL = 10 * time.Minute

	OAuthState        = "oauth_state"
	OAuthNonce        = "oauth_nonce"
	LoginNext         = "login_next"
	PendingDelegation = "pending_delegation"
)
