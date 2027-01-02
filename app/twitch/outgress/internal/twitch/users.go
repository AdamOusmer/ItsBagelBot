// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package twitch

import (
	"context"
	"net/url"
	"strings"
)

func (c *Client) UserIDsByLogin(ctx context.Context, logins []string) (map[string]string, error) {
	query := url.Values{"login": logins}
	users, err := readData[helixUser](ctx, c, helixRead{appTarget(), "/helix/users?" + query.Encode()})
	if err != nil {
		return nil, err
	}
	ids := make(map[string]string, len(users))
	for _, user := range users {
		ids[strings.ToLower(user.Login)] = user.ID
	}
	return ids, nil
}
