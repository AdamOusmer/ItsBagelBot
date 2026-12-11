// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gate

import (
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func NeedsTerms(account services.AccountState) bool {
	return kit.NeedsTerms(account.TermsVersion, account.Onboarded)
}

func marketingAskable(account services.AccountState) bool {
	return account.MarketingStatus == "none" && account.MarketingReachable
}

func NeedsMarketingChoice(svc *services.Services, account services.AccountState, s *session.Session) bool {
	if !marketingAskable(account) {
		return false
	}
	return session.IsSelfSignIn(s) && svc.Config.MailingAddress != ""
}

func NeedsReplayChoice(account services.AccountState, s *session.Session) bool {
	return session.IsSelfSignIn(s) && account.SessionReplay == nil
}

func NeedsConsent(svc *services.Services, account services.AccountState, s *session.Session) bool {
	return NeedsTerms(account) || NeedsMarketingChoice(svc, account, s) || NeedsReplayChoice(account, s)
}

func SessionReplay(svc *services.Services, account services.AccountState, s *session.Session) *services.ReplayApp {
	if !replayAllowed(svc, account, s) {
		return nil
	}
	return &svc.Config.Replay
}

func choseReplay(account services.AccountState) bool {
	return account.SessionReplay != nil && *account.SessionReplay && !NeedsTerms(account)
}

func replayAllowed(svc *services.Services, account services.AccountState, s *session.Session) bool {
	return session.IsSelfSignIn(s) && choseReplay(account) && svc.Config.Replay.Configured()
}
