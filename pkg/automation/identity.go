// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
)

func UserPasses(login string, id uint64, c *domain.UsersCondition) bool {
	switch {
	case userListed(login, id, c.Deny, c.DenyUserIDs):
		return false
	case len(c.Allow) == 0 && len(c.AllowIDs) == 0:
		return true
	}
	return userListed(login, id, c.Allow, c.AllowUserIDs)
}

func userListed(login string, id uint64, logins []string, ids []uint64) bool {
	return containsFold(logins, login) || (id != 0 && slices.Contains(ids, id))
}

func containsFold(list []string, value string) bool {
	return slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, value) })
}

func ListPasses(value string, allow, deny []string) bool {
	return !containsFold(deny, value) && (len(allow) == 0 || containsFold(allow, value))
}
