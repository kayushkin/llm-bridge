package msg

import "time"

// GoalRun keeps one session working toward an objective without the person
// typing "keep going" after every reply. At the end of each turn a model reads
// the agent's last message against the objective and the server decides, by
// the run's persistence level, whether to send the agent back to work, stop
// because the agent needs the person, or finish. A run stops by itself when it
// reaches its spending limit, its limit on continuations, or its time limit.
//
// A run may serve a project goal (project-store's goal_000001). When such a
// run finishes, the server marks that goal reached and tells the person, who
// can mark the run undone, which opens the goal again and sends the agent
// back to work with their note.
//
// A session holds at most one run that has not ended.
type GoalRun struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	// ProjectGoalID is the project goal the run serves, or "".
	ProjectGoalID string `json:"project_goal_id,omitempty"`
	// Objective is what done looks like, written so a reader without the
	// conversation can judge it.
	Objective   string             `json:"objective"`
	Persistence GoalRunPersistence `json:"persistence"`
	// MaximumCostUSD is the most the session may spend on the run, counted
	// from what the session had spent when the run started.
	MaximumCostUSD float64 `json:"maximum_cost_usd"`
	// MaximumContinuations is how many times the server may send the agent
	// back to work.
	MaximumContinuations int `json:"maximum_continuations"`
	// MaximumDurationMinutes is how long the run may last from its start;
	// 0 sets no time limit.
	MaximumDurationMinutes int          `json:"maximum_duration_minutes"`
	State                  GoalRunState `json:"state"`
	// StateReason says, in a sentence, why the run is in its state.
	StateReason string `json:"state_reason,omitempty"`
	// SpendAtStartUSD is what the session had spent when the run started.
	SpendAtStartUSD float64 `json:"spend_at_start_usd"`
	// SpentUSD is what the run has spent, as of its last check.
	SpentUSD          float64 `json:"spent_usd"`
	ContinuationsSent int     `json:"continuations_sent"`
	// NeedsPersonStreak counts the checks in a row that found the agent
	// waiting on the person.
	NeedsPersonStreak int `json:"needs_person_streak"`
	// WentBeyond is true once a push run, its objective met, sent the agent
	// one more pass to check and finish around it.
	WentBeyond bool `json:"went_beyond"`
	// SpendWarningSent is true once the person was told the run passed 80%
	// of its spending limit.
	SpendWarningSent bool `json:"spend_warning_sent"`
	// LastReport is the checker's summary of the agent's latest report.
	LastReport string `json:"last_report,omitempty"`
	// StartedBy is the principal that started the run, or "" for the
	// internal service.
	StartedBy  string     `json:"started_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// GoalRunPersistence is how hard a run pushes the agent toward its objective.
type GoalRunPersistence string

const (
	// GoalRunCareful stops for the person at the first open question, sends
	// the agent back only a few times, and stops when the objective is met.
	GoalRunCareful GoalRunPersistence = "careful"
	// GoalRunSteady lets the agent settle small choices itself and stops for
	// the person only on a decision only they can make, or after the agent
	// has been stuck on the person twice in a row.
	GoalRunSteady GoalRunPersistence = "steady"
	// GoalRunPush decides everything it safely can, works around what it can
	// work around, and once the objective is met sends the agent one more
	// pass to test, tidy and finish around it.
	GoalRunPush GoalRunPersistence = "push"
)

// GoalRunPersistences lists every persistence level, gentlest first.
var GoalRunPersistences = []GoalRunPersistence{GoalRunCareful, GoalRunSteady, GoalRunPush}

// GoalRunState is where a run stands.
type GoalRunState string

const (
	// GoalRunActive: the server checks each turn end and sends the agent back.
	GoalRunActive GoalRunState = "active"
	// GoalRunPaused: the person stopped the session or paused the run.
	GoalRunPaused GoalRunState = "paused"
	// GoalRunBlocked: the agent cannot go on without the person, or a turn
	// failed.
	GoalRunBlocked GoalRunState = "blocked"
	// GoalRunLimitReached: the run reached its spending, continuation or time
	// limit.
	GoalRunLimitReached GoalRunState = "limit_reached"
	// GoalRunComplete: the objective is met. The person may mark it undone.
	GoalRunComplete GoalRunState = "complete"
	// GoalRunStopped: the person ended the run.
	GoalRunStopped GoalRunState = "stopped"
)

// GoalRunStates lists every state.
var GoalRunStates = []GoalRunState{GoalRunActive, GoalRunPaused, GoalRunBlocked, GoalRunLimitReached, GoalRunComplete, GoalRunStopped}

// GoalRunCheck is one check of a run at a turn end: what the checker read in
// the agent's report and what the server decided.
type GoalRunCheck struct {
	ID        string `json:"id"`
	GoalRunID string `json:"goal_run_id"`
	// AllDone: the report says every part of the objective is done.
	AllDone bool `json:"all_done"`
	// WorkRemaining: the report names work of the objective the agent can
	// still do itself.
	WorkRemaining bool `json:"work_remaining"`
	// NeedsPerson: the report says the agent cannot go on without something
	// only the person can give.
	NeedsPerson bool `json:"needs_person"`
	// AsksPerson: the report asks the person anything, needed or not. A
	// careful run stops for any question; the others only for NeedsPerson.
	AsksPerson bool `json:"asks_person"`
	// Summary is the checker's sentence or two on where the work stands.
	Summary  string          `json:"summary"`
	Decision GoalRunDecision `json:"decision"`
	// SpentUSD is what the run had spent at the check.
	SpentUSD float64 `json:"spent_usd"`
	// Model is the model that answered.
	Model     string    `json:"model,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// GoalRunDecision is what the server did after a check.
type GoalRunDecision string

const (
	// GoalRunDecisionContinue: the agent was sent back to work.
	GoalRunDecisionContinue GoalRunDecision = "continue"
	// GoalRunDecisionGoBeyond: a push run's objective was met and the agent
	// was sent one more pass.
	GoalRunDecisionGoBeyond GoalRunDecision = "go_beyond"
	// GoalRunDecisionComplete: the run finished.
	GoalRunDecisionComplete GoalRunDecision = "complete"
	// GoalRunDecisionBlocked: the run stopped for the person.
	GoalRunDecisionBlocked GoalRunDecision = "blocked"
	// GoalRunDecisionLimitReached: the run stopped at a limit.
	GoalRunDecisionLimitReached GoalRunDecision = "limit_reached"
)

// GoalRunView is a run with its checks, newest check first.
type GoalRunView struct {
	Run    GoalRun        `json:"run"`
	Checks []GoalRunCheck `json:"checks"`
}

// StartGoalRunRequest is the body of POST /sessions/{id}/goal-runs. The
// server sends the objective to the session as its next message, with the
// instructions for the persistence level.
type StartGoalRunRequest struct {
	Objective      string             `json:"objective"`
	Persistence    GoalRunPersistence `json:"persistence"`
	MaximumCostUSD float64            `json:"maximum_cost_usd"`
	// MaximumContinuations of 0 takes the persistence level's own limit.
	MaximumContinuations   int    `json:"maximum_continuations,omitempty"`
	MaximumDurationMinutes int    `json:"maximum_duration_minutes,omitempty"`
	ProjectGoalID          string `json:"project_goal_id,omitempty"`
}

// UpdateGoalRunRequest is the body of PATCH
// /sessions/{id}/goal-runs/{goal_run_id}; a field left out keeps its value.
type UpdateGoalRunRequest struct {
	Objective              *string             `json:"objective,omitempty"`
	Persistence            *GoalRunPersistence `json:"persistence,omitempty"`
	MaximumCostUSD         *float64            `json:"maximum_cost_usd,omitempty"`
	MaximumContinuations   *int                `json:"maximum_continuations,omitempty"`
	MaximumDurationMinutes *int                `json:"maximum_duration_minutes,omitempty"`
}

// GoalRunNoteRequest is the body of resume and mark-undone: what the person
// wants the agent to know, sent with the message that puts it back to work.
// Mark-undone needs a note; resume takes one or none.
type GoalRunNoteRequest struct {
	Note string `json:"note,omitempty"`
}
