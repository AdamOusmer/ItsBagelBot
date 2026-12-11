// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

const SetupLogin = "_setup_required"

const (
	setupRewardID         = "setup-required"
	setupFilterValue      = "setup-required"
	setupRunTarget        = "setup-required"
	setupURL              = "https://example.com/setup-required"
	setupText             = "setup-required"
	legacySetupSceneValue = `"setup-required"`
	setupSceneValue       = `{"paramId":0,"id":0,"setup":"setup-required"}`
)

var fgSetupValues = map[string]bool{
	setupRewardID: true, SetupLogin: true, setupURL: true, legacySetupSceneValue: true, setupSceneValue: true,
}

func IsSetupValue(value any) bool {
	s, ok := value.(string)
	if !ok {
		return false
	}
	return fgSetupValues[s]
}
