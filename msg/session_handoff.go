package msg

import "time"

// A session is one chat, and what runs it can change: the harness, the
// machine, or only the model. Moving it to another instance is a handoff. The
// session id stays, so everything that points at the chat still does; the
// harness session underneath is a new one, told what came before.

// SessionRunsOn says what a session runs on at one moment.
type SessionRunsOn struct {
	Harness    Harness `json:"harness"`
	InstanceID string  `json:"instance_id,omitempty"`
	MachineID  string  `json:"machine_id,omitempty"`
	// MachineName is the machine's name when this was written, for display.
	MachineName string `json:"machine_name,omitempty"`
	// Model is the registry id of the model, empty when none is recorded.
	Model string `json:"model,omitempty"`
}

// SystemEvent subtypes that say what a session runs on changed, or that
// another session split off from it. Each carries SystemEvent.RunChange, and
// Message says the same in a sentence for a client that does not read it.
const (
	// SystemSubtypeSessionHandedOff: the session moved to another instance.
	SystemSubtypeSessionHandedOff = "session_handed_off"
	// SystemSubtypeSessionModelChanged: the same instance, another model.
	SystemSubtypeSessionModelChanged = "session_model_changed"
	// SystemSubtypeSessionForked is written into the session that was forked:
	// RunChange.ForkedSessionID is the new session, and To is what it runs on.
	SystemSubtypeSessionForked = "session_forked"
	// SystemSubtypeSessionHandoffFailed: a handoff the server started by itself
	// did not happen. Message says why. It carries no RunChange.
	SystemSubtypeSessionHandoffFailed = "session_handoff_failed"
)

// SessionRunChange is what a run-change event says.
type SessionRunChange struct {
	From SessionRunsOn `json:"from"`
	To   SessionRunsOn `json:"to"`
	// HandoffID is the handoff's record, on SystemSubtypeSessionHandedOff.
	HandoffID string `json:"handoff_id,omitempty"`
	// Cause says why it was handed off, on SystemSubtypeSessionHandedOff.
	Cause SessionHandoffCause `json:"cause,omitempty"`
	// Reason is the sentence the agent that moved the session gave, and
	// RequestedByAgentOfSessionID the session it runs in, when an agent did.
	Reason                      string `json:"reason,omitempty"`
	RequestedByAgentOfSessionID string `json:"requested_by_agent_of_session_id,omitempty"`
	// ForkedSessionID is the new session, on SystemSubtypeSessionForked.
	ForkedSessionID string `json:"forked_session_id,omitempty"`
	// SettingChanges is a sentence for each setting that changed with the
	// model because the new one does not take it: the effort, or persistent
	// mode. Message ends with the same sentences.
	SettingChanges []string `json:"setting_changes,omitempty"`
}

// SessionHandoffCause says why a session was handed off.
type SessionHandoffCause string

const (
	// SessionHandoffRequested: a person or a service asked for it.
	SessionHandoffRequested SessionHandoffCause = "requested"
	// SessionHandoffUsageLimit: it was asked for while the provider was
	// refusing the session's turns for a usage limit.
	SessionHandoffUsageLimit SessionHandoffCause = "usage_limit"
	// SessionHandoffCreditsRequired: the server did it by itself, because the
	// provider refused a new chat's first message for want of credits.
	SessionHandoffCreditsRequired SessionHandoffCause = "credits_required"
)

// SessionHandoff is the record of one handoff.
type SessionHandoff struct {
	ID        string              `json:"id"` // session_handoff_000001
	SessionID string              `json:"session_id"`
	From      SessionRunsOn       `json:"from"`
	To        SessionRunsOn       `json:"to"`
	Cause     SessionHandoffCause `json:"cause"`
	// FromHarnessSessionID is the harness's own conversation the session left
	// behind, empty when it had not started one. FromWorkingDir is the folder
	// it ran in.
	FromHarnessSessionID string `json:"from_harness_session_id,omitempty"`
	FromWorkingDir       string `json:"from_working_dir,omitempty"`
	ToWorkingDir         string `json:"to_working_dir,omitempty"`
	// ResumedHarnessSessionID is the harness conversation this handoff went
	// back to, when the session had run on this instance before and its
	// harness can carry on that conversation. Empty when it starts a new one.
	ResumedHarnessSessionID string `json:"resumed_harness_session_id,omitempty"`
	// ThroughEventID is the session's newest event when it was handed off.
	ThroughEventID int64 `json:"through_event_id"`
	// RequestedByPrincipalID is who asked; empty for the server itself.
	RequestedByPrincipalID string `json:"requested_by_principal_id,omitempty"`
	// RequestedByAgentOfSessionID is the session whose agent asked, acting for
	// that principal; empty when the person did. Reason is why, in the words
	// of whoever asked: an agent must say, a person need not.
	RequestedByAgentOfSessionID string    `json:"requested_by_agent_of_session_id,omitempty"`
	Reason                      string    `json:"reason,omitempty"`
	CreatedAt                   time.Time `json:"created_at"`
}

// HandoffSessionRequest is the body of POST /sessions/{id}/handoff. At least
// one of InstanceID and Model must change something.
type HandoffSessionRequest struct {
	// InstanceID is where the session goes; empty keeps the instance.
	InstanceID string `json:"instance_id,omitempty"`
	// Model is a model id, alias or role. Empty keeps the model on an
	// instance of the same harness, and takes the harness's default on another.
	Model string `json:"model,omitempty"`
	// ResendUnansweredMessage sends the session's last message again, when the
	// provider refused to answer it. It goes inside a bridge report of kind
	// BridgeReportKindHandoff, which chat clients fold, so the chat shows the
	// person's own words once.
	ResendUnansweredMessage bool `json:"resend_unanswered_message,omitempty"`
	// Reason is why, in one sentence, shown in the chat. A session's agent
	// must give one. It may move another session only to an instance of the
	// same harness and with the same model: changing either is the person's
	// choice, which an agent offers with a hand_off_session button.
	Reason string `json:"reason,omitempty"`
}

// HandoffSessionResponse answers POST /sessions/{id}/handoff.
type HandoffSessionResponse struct {
	Session ManagedSession `json:"session"`
	// Handoff is absent when only the model changed.
	Handoff *SessionHandoff `json:"handoff,omitempty"`
	// ResendError says why the unanswered message was not sent again, when
	// that was asked for and the session moved but the send failed.
	ResendError string `json:"resend_error,omitempty"`
}

// SessionHandoffOptions answers GET /sessions/{id}/handoff-options.
type SessionHandoffOptions struct {
	SessionID string        `json:"session_id"`
	Current   SessionRunsOn `json:"current"`
	// RefusedBecause says why the session cannot be handed off now, such as a
	// turn that is still running. Empty when it can.
	RefusedBecause string `json:"refused_because,omitempty"`
	// UsageLimit is the limit the provider refused the session's last turn
	// for, absent when it did not.
	UsageLimit *StatusRateLimit `json:"usage_limit,omitempty"`
	// UsageLimitIsForModelOnly is true when that limit holds the session's
	// model and not the whole subscription, so another model on the same
	// harness can carry on.
	UsageLimitIsForModelOnly bool `json:"usage_limit_is_for_model_only,omitempty"`
	// HasUnansweredMessage is true when the last message got no answer because
	// of that limit, so a handoff can send it again.
	HasUnansweredMessage bool                   `json:"has_unanswered_message,omitempty"`
	Options              []SessionHandoffOption `json:"options"`
}

// SessionHandoffFiles says what a session's folder is on the machine a
// handoff would take it to.
type SessionHandoffFiles string

const (
	// SessionHandoffFilesSame: the same machine, so the same files.
	SessionHandoffFilesSame SessionHandoffFiles = "same"
	// SessionHandoffFilesMatchingFolder: another machine, with a folder that
	// matches the session's: its own copy of the repository, or its own folder
	// of repositories. What the session did not push is not in it, and a
	// folder of repositories may lack the one it works in.
	SessionHandoffFilesMatchingFolder SessionHandoffFiles = "matching_folder"
	// SessionHandoffFilesAbsent: another machine, where no folder matches.
	SessionHandoffFilesAbsent SessionHandoffFiles = "absent"
)

// SessionHandoffOption is one instance a session could run on, its own
// included.
type SessionHandoffOption struct {
	// RunsOn names the instance, with the model the session would run there
	// when the request names none.
	RunsOn SessionRunsOn `json:"runs_on"`
	// IsCurrentInstance marks the instance the session runs on now, where only
	// the model can change.
	IsCurrentInstance bool `json:"is_current_instance,omitempty"`
	// UnavailableBecause says why the session cannot go there; empty when it
	// can.
	UnavailableBecause string `json:"unavailable_because,omitempty"`
	// UsageLimitReached says which limit of the harness's subscription is used
	// up for that model, such as "weekly limit at 100%". Empty when none is
	// known to be. The session can still go there.
	UsageLimitReached string `json:"usage_limit_reached,omitempty"`
	// Files says what of the session's folder is on the machine it would go
	// to. Empty when it cannot go there.
	Files SessionHandoffFiles `json:"files,omitempty"`
	// CarriesOnEarlierConversation is true when the session ran on this
	// instance before and its harness would carry on that conversation.
	CarriesOnEarlierConversation bool `json:"carries_on_earlier_conversation,omitempty"`
	// AvailableMemoryBytes is the machine's free memory, 0 when not known.
	AvailableMemoryBytes int64 `json:"available_memory_bytes,omitempty"`
	// Sessions is how many harness processes run there now.
	Sessions int `json:"sessions"`
	// BusyBecause says what makes the machine busy, such as "it averaged 93%
	// CPU over the last 5 minutes". Empty when it is not, or when it sent no
	// reading that could say. The session can still go there.
	BusyBecause string `json:"busy_because,omitempty"`
}
