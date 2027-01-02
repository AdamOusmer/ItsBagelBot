package repository

import (
	"ItsBagelBot/internal/domain/lifecycle"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"errors"
	"time"
)

type accountStanding struct {
	serviceBanned bool
	onboarded     bool
}

type lifecycleTransition struct {
	accountStanding
	state            *lifecycle.State
	request          usersrpc.LifecycleRequest
	now              time.Time
	beforeGeneration int64
}

var lifecycleActions = map[usersrpc.LifecycleAction]func(*lifecycleTransition) (bool, error){
	usersrpc.LifecycleSeedAck:           (*lifecycleTransition).acknowledgeSeed,
	usersrpc.LifecycleSeed:              (*lifecycleTransition).seed,
	usersrpc.LifecycleSeedBlocked:       (*lifecycleTransition).seedBlocked,
	usersrpc.LifecycleEnable:            (*lifecycleTransition).enable,
	usersrpc.LifecycleDisable:           (*lifecycleTransition).disable,
	usersrpc.LifecycleSubscriptionOwned: (*lifecycleTransition).recordSubscriptions,
	usersrpc.LifecycleVerifiedUnban:     (*lifecycleTransition).verifyUnban,
	usersrpc.LifecycleBan:               (*lifecycleTransition).observeModeration,
	usersrpc.LifecycleUnban:             (*lifecycleTransition).observeModeration,
	usersrpc.LifecycleTimeout:           (*lifecycleTransition).observeModeration,
	usersrpc.LifecycleGrantMissing:      (*lifecycleTransition).loseGrant,
	usersrpc.LifecycleGrantRestored:     (*lifecycleTransition).restoreGrant,
	usersrpc.LifecycleEngage:            (*lifecycleTransition).engage,
	usersrpc.LifecycleDormancyClaim:     (*lifecycleTransition).claimDormancy,
	usersrpc.LifecycleDormancyProbe:     (*lifecycleTransition).probeDormancy,
	usersrpc.LifecycleDormancyLive:      (*lifecycleTransition).postponeLiveDormancy,
	usersrpc.LifecycleDormancyDefer:     (*lifecycleTransition).deferDormancy,
	usersrpc.LifecycleDormancy:          (*lifecycleTransition).enterDormancy,
	usersrpc.LifecycleRetry:             (*lifecycleTransition).ownerRetry,
	usersrpc.LifecycleEnrollRetry:       (*lifecycleTransition).retryEnrollment,
	usersrpc.LifecycleScopeMissing:      (*lifecycleTransition).observeScopeMissing,
	usersrpc.LifecycleDegradedRetry:     (*lifecycleTransition).retryDegraded,
	usersrpc.LifecycleGrantSaved:        (*lifecycleTransition).resumeAfterReconnect,
	usersrpc.LifecycleOnboarded:         (*lifecycleTransition).resumeAfterOnboarding,
	usersrpc.LifecycleClaim:             (*lifecycleTransition).claimRecovery,
	usersrpc.LifecycleRecoverySuccess:   (*lifecycleTransition).completeRecovery,
	usersrpc.LifecycleRecoveryFailed:    (*lifecycleTransition).completeRecovery,
	usersrpc.LifecycleControlClaim:      (*lifecycleTransition).claimControlRepair,
	usersrpc.LifecycleControlSuccess:    (*lifecycleTransition).completeControlRepair,
	usersrpc.LifecycleControlFailed:     (*lifecycleTransition).completeControlRepair,
	usersrpc.LifecycleCleanupClaim:      (*lifecycleTransition).claimCleanup,
	usersrpc.LifecycleCleanupSuccess:    (*lifecycleTransition).completeCleanup,
	usersrpc.LifecycleCleanupFailed:     (*lifecycleTransition).completeCleanup,
	usersrpc.LifecycleNoticeAck:         (*lifecycleTransition).acknowledgeNotice,
	usersrpc.LifecycleNoticeClaim:       (*lifecycleTransition).claimNotice,
	usersrpc.LifecycleRetractionAck:     (*lifecycleTransition).acknowledgeRetraction,
	usersrpc.LifecycleTimeoutExpired:    (*lifecycleTransition).expireTimeout,
}

func transitionLifecycle(s *lifecycle.State, r usersrpc.LifecycleRequest, now time.Time, account accountStanding) (bool, error) {
	apply, found := lifecycleActions[r.Action]
	if !found {
		return false, errors.New("unknown lifecycle action")
	}
	return apply(&lifecycleTransition{accountStanding: account, state: s, request: r, now: now, beforeGeneration: s.AdmissionGeneration})
}
func (t *lifecycleTransition) bump() { t.state.AdmissionGeneration = t.beforeGeneration + 1 }
func (t *lifecycleTransition) incident(reason string) {
	s := t.state
	if s.IncidentReason == lifecycle.ReasonScopeMissing && reason != lifecycle.ReasonScopeMissing {
		t.retractIncident()
		s.IncidentID = ""
	}
	if s.IncidentID == "" {
		s.IncidentID = lifecycleIdentity()
		s.IncidentAnnounced = false
		s.NoticeDeadline = t.now.Add(24 * time.Hour)
		s.NoticeNextAttemptAt = t.now
	}
	s.IncidentReason = reason
}
func (t *lifecycleTransition) restrict() {
	s := t.state
	if s.GrantHealth == lifecycle.GrantMissing || !s.DesiredEnabled {
		s.ControlRepairAt = time.Time{}
	}
	s.NormalCleanupAt = t.now
	s.NormalCleanupAttempts = 0
	s.OperationID = ""
	s.NextAttemptAt = time.Time{}
	s.RuntimeState = lifecycle.Disabled
	if s.DesiredEnabled {
		s.RuntimeState = lifecycle.Blocked
	}
}
func (t *lifecycleTransition) canRecover() bool {
	if !t.state.DesiredEnabled {
		return false
	}
	if t.serviceBanned {
		return false
	}
	if t.state.ChatRestriction != lifecycle.RestrictionNone {
		return false
	}
	return t.state.GrantHealth != lifecycle.GrantMissing
}
func (t *lifecycleTransition) recover() {
	if !t.canRecover() {
		return
	}
	s := t.state
	s.NormalCleanupAt = time.Time{}
	s.NormalCleanupAttempts = 0
	s.Attempts = 0
	if !t.onboarded {
		t.activate()
		return
	}
	s.RuntimeState = lifecycle.Recovering
	s.OperationID = lifecycleIdentity()
	s.NextAttemptAt = t.now
	t.bump()
}
func (t *lifecycleTransition) activate() {
	s := t.state
	s.GrantHealth = lifecycle.GrantHealthy
	s.RuntimeState = lifecycle.Active
	s.LastEngagedAt = t.now
	s.OperationID = ""
	s.NextAttemptAt = time.Time{}
	s.DegradedRetries = 0
	t.retractIncident()
	s.IncidentID = ""
	s.IncidentReason = ""
	s.IncidentAnnounced = false
	s.LastFailure = ""
	t.bump()
}

func (t *lifecycleTransition) sameGeneration() bool {
	return t.request.AdmissionGeneration == t.state.AdmissionGeneration
}
func (t *lifecycleTransition) activeGeneration() bool {
	return t.state.RuntimeState == lifecycle.Active && t.sameGeneration()
}
func (t *lifecycleTransition) recoveryMatches() bool {
	if t.state.RuntimeState != lifecycle.Recovering {
		return false
	}
	if t.request.OperationID != t.state.OperationID {
		return false
	}
	return t.sameGeneration()
}
func (t *lifecycleTransition) hasRecoveryIdentity() bool {
	return t.request.OperationID != "" && t.recoveryMatches()
}
func (t *lifecycleTransition) freshGrant() bool {
	r := t.request
	if r.ObservedAt.IsZero() {
		return false
	}
	if r.EventID == "" {
		return false
	}
	if !t.sameGeneration() {
		return false
	}
	return r.EventID != t.state.GrantEventID
}
