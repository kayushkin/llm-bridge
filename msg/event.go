package msg

import (
	"encoding/json"
	"time"
)

// Event is the unified harness event type.
// All harness-specific events are normalized into this structure.
type Event struct {
	Type    EventType `json:"type"`
	Harness Harness   `json:"harness"`

	// BridgeSessionID is bridge-server's stable session id — the routing and
	// storage key. Bridges stamp every event with the same id bridge-server
	// passed in at session start. Required.
	BridgeSessionID string `json:"bridge_session_id"`

	// HarnessSessionID is the harness-internal id at the time of emission
	// (Codex thread_id, Claude session_id, ...). Rotates when the harness mints
	// a new internal id (resume, fork). Informational — bridge-server stores
	// the latest reported value on the session row but never routes on it.
	HarnessSessionID string `json:"harness_session_id,omitempty"`

	CompletionID string `json:"completion_id,omitempty"`

	// ClientRequestID is the caller-minted per-turn identifier forwarded from
	// SendMessageRequest. Stamped on every event the bridge emits for that
	// turn so producers can correlate server-side state with their outbound
	// request. Empty for events outside a turn (session_state, system, etc.)
	// and for turns where the caller didn't supply one.
	ClientRequestID string `json:"client_request_id,omitempty"`

	// SenderPrincipalID is principal-store's id of the person who wrote a
	// user_message, or shared the file of a session_file event, set by the
	// server from the request's caller. Empty when the caller acted as no
	// principal (the internal service, a harness, an agent).
	SenderPrincipalID string `json:"sender_principal_id,omitempty"`
	// SenderDisplayName is that principal's name when the message was
	// written, carried beside the id for display only; never look a
	// principal up by it.
	SenderDisplayName string `json:"sender_display_name,omitempty"`
	// SenderSessionID is the session whose agent wrote a user_message, or
	// shared the file of a session_file event, set by the server from the
	// token the agent presented or the button it offered. SenderPrincipalID
	// is then the principal that session acts as, who did not write it: a
	// message with a SenderSessionID is never a person's own words.
	SenderSessionID string `json:"sender_session_id,omitempty"`
	// SenderSessionDisplayName is that session's name when the message was
	// written, for display only.
	SenderSessionDisplayName string `json:"sender_session_display_name,omitempty"`
	// WrittenByHarness is true on a user_message the harness put into the
	// conversation by itself: the size of a picture it showed the model, the
	// summary that replaces a conversation that ran out of room. Nobody sent
	// it, so it has no sender, and a view never draws it as the words of a
	// person or of another session.
	WrittenByHarness bool `json:"written_by_harness,omitempty"`

	// TurnID is the bridge-server-minted identifier for an entire turn —
	// from a user_message through every event it produces (init,
	// task_progress, one or more assistant message bubbles, tool calls,
	// etc.) until the terminating result/error. Coarser than MessageID,
	// which scopes to a single message bubble. Empty between turns.
	TurnID string `json:"turn_id,omitempty"`

	// MessageID is the canonical bridge-server-assigned identifier for the
	// chat message this event belongs to (ULID, "msg_…"). Stable across SSE
	// reconnects and harness restarts. Empty for bookkeeping events
	// (system, session_state, session_info, harness_id_set) that do not
	// belong to a user-visible message bubble.
	MessageID string `json:"message_id,omitempty"`

	// HarnessMessageID is the harness-native identifier for the same logical
	// message (e.g. Claude Code's msg_…). Used for reconciliation when a
	// harness resumes and re-emits prior messages. Empty when the harness
	// does not surface one.
	HarnessMessageID string `json:"harness_message_id,omitempty"`

	// HarnessParentID is the harness-native id of the parent invocation this
	// event descends from — for Claude Code, the spawning Task/Agent tool's
	// tool_use_id (raw stream-json field: parent_tool_use_id). Non-empty only on
	// harness-internal subagent events; the adapter uses it to demux subagents
	// into their own bridge sessions (llm-bridge-server docs/plans/TEAM-ORCHESTRATION.md §21.4). Empty for an
	// agent's own (non-subagent) events.
	HarnessParentID string `json:"harness_parent_id,omitempty"`

	Timestamp time.Time `json:"timestamp"`

	// Content — at most one of these will be populated based on Type.
	Result     *ResultEvent     `json:"result,omitempty"`
	Stream     *HarnessStream   `json:"stream,omitempty"`
	Block      *BlockEvent      `json:"block,omitempty"`
	ToolCall   *ToolCallEvent   `json:"tool_call,omitempty"`
	ToolResult *ToolResultEvent `json:"tool_result,omitempty"`
	Thinking   *ThinkingEvent   `json:"thinking,omitempty"`
	Plan       *PlanEvent       `json:"plan,omitempty"`
	System     *SystemEvent     `json:"system,omitempty"`
	Approval   *ApprovalEvent   `json:"approval,omitempty"`
	Error      *ErrorEvent      `json:"error,omitempty"`
	State      *StateEvent      `json:"state,omitempty"`
	Info       *SessionInfo     `json:"info,omitempty"`
	Hook       *HookEvent       `json:"hook,omitempty"`
	// Deprecated: AgentState was a coarser projection of SessionState. With
	// SessionState extended to 13 values, the projection is no longer needed.
	// Consumers should switch on State (StateEvent) directly. Field kept
	// during the migration window so existing emitters compile.
	AgentState    *AgentStateEvent    `json:"agent_state,omitempty"`
	UsageTotal    *UsageTotalEvent    `json:"usage_total,omitempty"`
	TurnComplete  *TurnCompleteEvent  `json:"turn_complete,omitempty"`
	APICall       *APICallEvent       `json:"api_call,omitempty"`
	APISpendTotal *APISpendTotalEvent `json:"api_spend_total,omitempty"`
	SessionCost   *SessionCostEvent   `json:"session_cost,omitempty"`
	// Status is the body of an EventSessionStatus. See SessionStatus.
	Status *SessionStatus `json:"status,omitempty"`
	// SessionFile is the body of an EventSessionFile.
	SessionFile *SessionFile `json:"session_file,omitempty"`
	// SessionAction is the body of an EventSessionAction.
	SessionAction *SessionAction `json:"session_action,omitempty"`

	// DerivedFrom lists the upstream event ids this event was synthesized
	// from, when llm-bridge-server (or a harness) emits a convenience event
	// derived from one or more raw events. Empty when the event is a
	// first-class observation rather than a derivation. Used by consumers
	// that want to retract or dedupe derived events.
	DerivedFrom []string `json:"derived_from,omitempty"`

	// Raw preserves the original event JSON from the harness for pass-through.
	Raw json.RawMessage `json:"raw,omitempty"`

	// Extensions holds bridge-specific typed data not yet in the canonical schema.
	Extensions map[string]json.RawMessage `json:"extensions,omitempty"`

	Overflow map[string]json.RawMessage `json:"_overflow,omitempty"`
}

// HarnessMessageIDOf extracts the harness-native message id from an event,
// looking in the variant fields where harnesses typically place it.
// Returns "" when no harness id is present (true for thinking, for
// system/state/info events, and for harnesses that simply don't surface one).
func HarnessMessageIDOf(ev *Event) string {
	if ev == nil {
		return ""
	}
	if ev.Stream != nil && ev.Stream.MessageID != "" {
		return ev.Stream.MessageID
	}
	if ev.Block != nil && ev.Block.MessageID != "" {
		return ev.Block.MessageID
	}
	if ev.ToolCall != nil && ev.ToolCall.MessageID != "" {
		return ev.ToolCall.MessageID
	}
	if ev.ToolResult != nil && ev.ToolResult.MessageID != "" {
		return ev.ToolResult.MessageID
	}
	if ev.Result != nil && ev.Result.Message != nil && ev.Result.Message.ID != "" {
		return ev.Result.Message.ID
	}
	return ""
}

// ResultEvent is a completed harness run. Also reused as the payload for
// EventUserMessage events to record what the user sent: Text holds plain-text
// input; Blocks holds multimodal input (text/image/document/audio/video).
// The two are mutually exclusive at the request boundary.
type ResultEvent struct {
	Text             string          `json:"text"`
	Blocks           []ContentBlock  `json:"blocks,omitempty"`
	Message          *Message        `json:"message,omitempty"`
	IsError          bool            `json:"is_error,omitempty"`
	StructuredOutput json.RawMessage `json:"structured_output,omitempty"`

	Usage TokenUsage `json:"usage"`
	// Cost is what THIS turn cost, never a running total. A harness whose
	// upstream reports a cumulative figure converts it before emitting:
	// Claude Code's `total_cost_usd` is cumulative for the CLI process and
	// resets when the process restarts, and summing it once per turn is how
	// log-store recorded $267.71 for a session whose calls cost $97.60
	// (measured 2026-09-16). Consumers sum it across turns.
	Cost          *Cost        `json:"cost,omitempty"`
	DurationMS    int64        `json:"duration_ms,omitempty"`
	DurationAPIMS int64        `json:"duration_api_ms,omitempty"`
	NumTurns      int          `json:"num_turns,omitempty"`
	APICalls      int          `json:"api_calls,omitempty"`
	Model         string       `json:"model,omitempty"`
	APICallUsages []TokenUsage `json:"api_call_usages,omitempty"`

	// ToolEvents is empty on every live result event, from every harness.
	// Measured 2026-08-22 across ~/repos: 28 non-test ResultEvent
	// constructions in 13 repos, of which 2 set this field — both in
	// import_history.go's translateAssistantEvent (llm-bridge-claudecode
	// and llm-bridge-copilotcli, one authoring pasted twice), reachable
	// only from the -import-history subcommand that replays a stored
	// session .jsonl. None of the 24 constructions on the live event path
	// set it.
	//
	// So a consumer that reads ToolEvents off a live result cannot tell
	// "no tools ran" from "no harness fills this". log-store's
	// internal/logstack/forward.go is the only reader on this box and
	// derives its ToolCalls count from len(ToolEvents), which is
	// therefore structurally 0 for every live session.
	//
	// The tool data does exist: llm-bridge-server's
	// internal/harness/derivation.go accumulates the same ToolSummary
	// type from the raw tool_call/tool_result stream, pairing call to
	// result by tool_use_id, and emits it centrally for every harness as
	// TurnCompleteEvent.ToolCalls.
	//
	// Whether to delete this field in favor of that one, or keep both
	// and define what each means, is an open question — noteboard card
	// d1f0aa38. This comment only stops the field reading as populated.
	ToolEvents []ToolSummary `json:"tool_events,omitempty"`
}

// ToolSummary records a tool invocation. It is the element type of both
// TurnCompleteEvent.ToolCalls, which is filled per turn, and
// ResultEvent.ToolEvents, which nothing fills on the live path — see
// the note on that field.
type ToolSummary struct {
	Tool   string `json:"tool"`
	Input  string `json:"input,omitempty"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// HarnessStream is a streaming text/content event from the harness.
// Named HarnessStream to avoid collision with StreamEvent (API-level streaming).
//
// EventStream carries true incremental deltas (token chunks, partial JSON,
// thinking summary chunks). Whole finished content blocks ride EventBlock
// instead — see BlockEvent. A harness emits EventStream only when it has
// granular streaming enabled (e.g. Claude Code with --include-partial-messages).
type HarnessStream struct {
	Delta     *BlockDelta `json:"delta,omitempty"`
	MessageID string      `json:"message_id,omitempty"`
	Hidden    bool        `json:"hidden,omitempty"`
}

// BlockEvent carries one finished content block from a harness assistant
// message. Distinct from EventStream: EventBlock is one-shot per completed
// block (the block has stopped accumulating); EventStream is incremental.
//
// Block is the discriminated-union content carrier from msg/content.go,
// covering text, thinking, tool_use, tool_result, images, etc. — every
// content variant a harness might surface.
//
// MessageID is the harness-native id of the assistant message containing
// this block (e.g. Claude Code's msg_…), used for grouping multiple blocks
// from the same model turn into one chat bubble. Index matches the block's
// position in the original message's content array.
type BlockEvent struct {
	Index     int           `json:"index"`
	MessageID string        `json:"message_id,omitempty"`
	Block     *ContentBlock `json:"block"`
}

// ToolCallEvent is a tool being invoked.
//
// MessageID is the harness-native id of the assistant bubble that contained
// this tool_use block (e.g. Claude Code's msg_…). It's the same id the
// surrounding text/thinking events carry on HarnessStream.MessageID — so the
// bridge server can group tool_call events into their bubble without parsing
// the raw harness payload.
type ToolCallEvent struct {
	ToolID    string          `json:"tool_id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	MessageID string          `json:"message_id,omitempty"`
}

// ToolResultEvent is the output of a tool invocation.
//
// MessageID mirrors ToolCallEvent.MessageID — the harness-native id of the
// bubble that contained the tool_result block.
//
// Output is the result's text. Content holds the blocks that are not text —
// an image the tool returned, such as a screenshot or an image file the agent
// read — as canonical blocks, so a client can draw them without reading a
// harness's raw frame. Text stays in Output and is not repeated here.
type ToolResultEvent struct {
	ToolID    string         `json:"tool_id"`
	Name      string         `json:"name"`
	Output    string         `json:"output"`
	Content   []ContentBlock `json:"content,omitempty"`
	IsError   bool           `json:"is_error,omitempty"`
	MessageID string         `json:"message_id,omitempty"`
}

// SessionFileSharer says who put a file into a session.
type SessionFileSharer string

const (
	// SessionFileSharedByUser is a file a person uploaded to the session.
	SessionFileSharedByUser SessionFileSharer = "user"
	// SessionFileSharedByAgent is a file the session's agent published for
	// the person to see.
	SessionFileSharedByAgent SessionFileSharer = "agent"
)

// SessionFile is one file shared into a session, in either direction.
//
// FileID is file-store's id for the bytes (`file_000001`); llm-bridge-server
// owns which session a file belongs to and serves the content at
// GET /sessions/{id}/files/{file_id}/content. Path is where the agent can
// read the same bytes on the host running the session.
//
// SourcePath and Generation say where the file came from. SourcePath is the
// absolute path the sharer read the bytes from on its own machine, as the
// session's agent stated it when sharing; the server records it and never
// opens it. It is empty for a file a person uploaded. Generation is set only
// for an image the bridge's image route made.
//
// WidthPixels and HeightPixels are how large a picture or a video is as a
// browser draws it, turned the way the file says the camera was held, so a page
// can keep its place before the bytes arrive. Both are 0 for any other file and
// for one whose size the server could not read.
type SessionFile struct {
	FileID       string                 `json:"file_id"`
	SessionID    string                 `json:"session_id"`
	Filename     string                 `json:"filename"`
	MediaType    string                 `json:"media_type"`
	SizeBytes    int64                  `json:"size_bytes"`
	SharedBy     SessionFileSharer      `json:"shared_by"`
	Path         string                 `json:"path"`
	SourcePath   string                 `json:"source_path,omitempty"`
	Generation   *SessionFileGeneration `json:"generation,omitempty"`
	WidthPixels  int                    `json:"width_pixels,omitempty"`
	HeightPixels int                    `json:"height_pixels,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// SessionFileGeneration is how the image route made a shared image: the
// prompt it was given, the reference images it was shown, and the harness
// instance (image_generation.instance_id) that painted it.
type SessionFileGeneration struct {
	Prompt              string   `json:"prompt"`
	ReferenceImagePaths []string `json:"reference_image_paths,omitempty"`
	InstanceID          string   `json:"instance_id"`
}

// ThinkingEvent is a thinking/reasoning event.
type ThinkingEvent struct {
	Text    string `json:"text"`
	Subtype string `json:"subtype,omitempty"` // "", "summary"
}

// PlanEvent is a structured task-planning event (distinct from thinking).
type PlanEvent struct {
	Text string `json:"text"`
}

// SystemEvent is a system-level notification.
//
// ToolUseID / TaskID / Description / LastToolName are populated for the
// "task_progress" subtype (Claude Code's narration of an in-flight tool
// call). ToolUseID is the harness-native tool id (e.g. Anthropic's
// toolu_…) — the bridge server uses it to resolve the event back to the
// containing message bubble and stamp MessageID/HarnessMessageID.
//
// TaskStatus / TaskSummary / TaskOutputFile are populated for the frames that
// close a subagent task out ("task_updated", "task_notification"). A subagent
// emits no result event of its own, so TaskStatus reaching a terminal value is
// the ONLY signal that its session should stop being running — see
// llm-bridge-server internal/harness/subagent.go. It is a required field of
// those two subtypes in every practical sense: without it the event says
// "something about a task changed" and names the task, which settles nothing.
//
// These exist because both the adapter and the bridge server were parsing the
// harness's raw frame to recover the status — two independent readers of one
// wire format, the second of which breaks silently when the harness renames a
// field. Adapters populate these from whatever their harness calls them;
// consumers read only these. The one exception is SubagentSessionID, which
// names a bridge session and so can only come from the server that mints it.
type SystemEvent struct {
	Subtype      string `json:"subtype"`
	Message      string `json:"message,omitempty"`
	Attempt      int    `json:"attempt,omitempty"`
	MaxRetries   int    `json:"max_retries,omitempty"`
	RetryDelayMS int    `json:"retry_delay_ms,omitempty"`
	ErrorStatus  int    `json:"error_status,omitempty"`
	ErrorType    string `json:"error_type,omitempty"`
	ToolUseID    string `json:"tool_use_id,omitempty"`
	TaskID       string `json:"task_id,omitempty"`
	Description  string `json:"description,omitempty"`
	LastToolName string `json:"last_tool_name,omitempty"`

	// TaskType is what kind of background work the task is — see
	// TaskTypeIsAgent. Only "task_started" carries it, so a consumer that needs
	// it on the terminal frames must remember it from there.
	TaskType string `json:"task_type,omitempty"`
	// SubagentType is the agent role a subagent was spawned as ("Explore",
	// "general-purpose", ...). Empty for a task that is not an agent.
	SubagentType string `json:"subagent_type,omitempty"`
	// SubagentSessionID is the bridge session id of the subagent this task
	// spawned — the id a client follows to read what the subagent did.
	//
	// The bridge SERVER owns this field and is the only thing that may set it:
	// it mints the session, so it is the only party that knows the id. An
	// adapter must leave it empty — a harness only ever knows its own native
	// task id, and a client that joined on that name instead would be matching
	// on a harness-scoped string rather than the id the session store handed
	// out.
	//
	// Empty means no session, which is a real answer and not a gap to paper
	// over: a backgrounded shell task never gets one (see TaskTypeIsAgent).
	SubagentSessionID string `json:"subagent_session_id,omitempty"`
	// SubagentHarnessSessionID is the harness's own session id for the
	// subagent this task spawned, on "task_started", when the harness gives a
	// subagent a session of its own: Codex runs each spawned agent as a thread
	// with its own id and rollout file. The server keys the subagent's session
	// row on it, so the row it mints at the announcement and the one discovery
	// finds from the rollout are one row.
	//
	// Empty when the harness has no such id. Claude Code is that case: its
	// subagents share the parent's session, and the server keys their rows on
	// "agent-<task id>", the name of the transcript Claude Code writes.
	SubagentHarnessSessionID string `json:"subagent_harness_session_id,omitempty"`
	// ParentTaskID is the task id of the subagent that started this task, on
	// "task_started", when a subagent started it and not the session itself: a
	// subagent can spawn a subagent, and can run a shell command of its own.
	// It names a TaskID an earlier task_started on the same stream announced.
	//
	// Empty when the session itself started the task, and from a harness that
	// does not report who did.
	ParentTaskID string `json:"parent_task_id,omitempty"`
	// TaskStatus is the task's lifecycle status, normalized across the
	// subtypes that report it. Terminal values are TaskStatusCompleted,
	// TaskStatusFailed and TaskStatusCancelled; TaskStatusInProgress is not
	// terminal. An unrecognized value must be treated as non-terminal, so a
	// status a harness adds later cannot settle a session by accident.
	TaskStatus string `json:"task_status,omitempty"`
	// TaskSummary is the subagent's own report of what it did, as the harness
	// summarized it. This is what a UI should show when the task closes; it is
	// the payload the whole notification exists to deliver.
	TaskSummary string `json:"task_summary,omitempty"`
	// TaskOutputFile is the path to the subagent's full transcript, when the
	// harness writes one. Diagnostic: a consumer may link it, but must not
	// require it, and must not read it to reconstruct the summary.
	TaskOutputFile string `json:"task_output_file,omitempty"`

	// BackgroundTasks is the harness's own list of every background task that
	// is running now, on a SystemSubtypeBackgroundTasksChanged frame. It is the
	// whole list each time, not a delta: an empty list on that subtype means
	// nothing is running in the background any more. Read it only on that
	// subtype — on every other frame it is empty because it was not reported.
	//
	// This is the source for "is background work running". Counting
	// task_started against the closing frames reconstructs the same fact from
	// parts, and drifts the first time a frame is missed.
	BackgroundTasks []BackgroundTask `json:"background_tasks,omitempty"`

	// Status is what a `status` subtype reports the harness to be doing on
	// its own initiative — SystemStatusCompacting while it compacts context
	// without having been asked. Empty on a `status` frame means whatever was
	// being reported has ended.
	Status string `json:"status,omitempty"`
	// CompactResult is how a compaction ended ("success", ...), on the
	// `status` frame that closes it.
	CompactResult string `json:"compact_result,omitempty"`

	// RateLimitStatus, RateLimitType and RateLimitResetsAt carry a
	// `rate_limit` subtype's report: the provider's verdict (RateLimitAllowed,
	// RateLimitAllowedWarning, RateLimitRejected), the window it concerns
	// (five_hour, seven_day, ...) and when that window resets, unix seconds.
	RateLimitStatus   string `json:"rate_limit_status,omitempty"`
	RateLimitType     string `json:"rate_limit_type,omitempty"`
	RateLimitResetsAt int64  `json:"rate_limit_resets_at,omitempty"`

	// HeldMessageID names a message the server held instead of sending,
	// because it was about to restart, on the three held-message subtypes
	// (SystemSubtypeMessageHeldForRestart and the two that close it). The
	// server mints it; a client pairs the frames by it. On the held frame,
	// Message is the held text.
	HeldMessageID string `json:"held_message_id,omitempty"`

	// RunChange says what the session ran on and what it runs on now, on the
	// subtypes SystemSubtypeSessionHandedOff, SystemSubtypeSessionModelChanged
	// and SystemSubtypeSessionForked.
	RunChange *SessionRunChange `json:"run_change,omitempty"`
}

// The three SystemEvent subtypes of a message the server held because it was
// about to restart. A server that is waiting for running work to finish
// before a restart starts no new turns: it keeps each message sent in that
// time, says so with SystemSubtypeMessageHeldForRestart, and sends the message
// once the wait ends, here or from the restarted server.
// SystemSubtypeHeldMessageDelivered follows when the message was sent, after
// its own user_message event; SystemSubtypeHeldMessageDeliveryFailed when the
// send was refused, with the reason in Message.
const (
	SystemSubtypeMessageHeldForRestart     = "message_held_for_restart"
	SystemSubtypeHeldMessageDelivered      = "held_message_delivered"
	SystemSubtypeHeldMessageDeliveryFailed = "held_message_delivery_failed"
)

// SystemSubtypeConversationRestored is the SystemEvent subtype the server
// writes into a session when the harness's own copy of the conversation was
// missing from disk and the server put it back before resuming: from its
// conversation archive, or rebuilt from the session's event log. Message
// says which, in a sentence a person can read in the chat.
const SystemSubtypeConversationRestored = "conversation_restored"

// SystemSubtypeMissedMessagesTold is the SystemEvent subtype a harness bridge
// sends when the conversation it resumed holds the messages it was started
// with in `missed_messages`: what the chat said on another harness or machine
// while this conversation was away. The server sends them at every start
// until this event comes.
const SystemSubtypeMissedMessagesTold = "missed_messages_told"

// SystemSubtypeBackgroundTasksChanged is the SystemEvent subtype on which a
// harness reports its full list of running background tasks — see
// SystemEvent.BackgroundTasks.
const SystemSubtypeBackgroundTasksChanged = "background_tasks_changed"

// BackgroundTask is one running background task as the harness lists it.
type BackgroundTask struct {
	// TaskID is the harness's own id for the task, the same id the
	// task_started / task_progress / task_notification frames carry.
	TaskID string `json:"task_id"`
	// TaskType is the kind of work — see the TaskType constants below.
	TaskType string `json:"task_type,omitempty"`
	// Description is the harness's short label for the task.
	Description string `json:"description,omitempty"`
}

// Task lifecycle statuses carried on SystemEvent.TaskStatus.
//
// TaskStatusInProgress is deliberately not terminal: a task that is still
// running must keep its session running.
const (
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
	TaskStatusFailed     = "failed"
	TaskStatusCancelled  = "cancelled"
)

// Task kinds carried on SystemEvent.TaskType.
//
// A harness reports background work of several kinds through one task
// vocabulary, and only some of it is an agent. A backgrounded shell command
// gets the same task_started / task_notification frames a subagent does, so a
// consumer that treats every task as an agent will mint a session for `sleep 2`
// — which is exactly what happened on this host before TaskType was surfaced.
//
// Values observed in Claude Code 2.1.220.
const (
	TaskTypeLocalAgent    = "local_agent"    // a subagent (the Agent tool)
	TaskTypeLocalWorkflow = "local_workflow" // a workflow subagent
	TaskTypeRemoteAgent   = "remote_agent"   // an agent running elsewhere
	TaskTypeLocalBash     = "local_bash"     // a backgrounded shell command — NOT an agent
)

// TaskTypeIsAgent reports whether a task kind is an agent that deserves its own
// session.
//
// Unrecognized kinds are NOT agents. That direction is deliberate: promoting an
// unknown kind mints a bogus session and links it into the management tree,
// while declining one only omits a session that can still be recovered later
// from the harness's own on-disk record. Callers should log an unrecognized
// kind rather than pass over it silently, so a new one is visible.
func TaskTypeIsAgent(taskType string) bool {
	switch taskType {
	case TaskTypeLocalAgent, TaskTypeLocalWorkflow, TaskTypeRemoteAgent:
		return true
	default:
		return false
	}
}

// TaskStatusIsTerminal reports whether status means the task will produce no
// further work. Unrecognized values are NOT terminal — a harness that invents
// a new status must not silently settle a session that is still running.
func TaskStatusIsTerminal(status string) bool {
	switch status {
	case TaskStatusCompleted, TaskStatusFailed, TaskStatusCancelled:
		return true
	default:
		return false
	}
}

// ApprovalEvent represents a permission request or response.
//
// Deprecated: emit HookEvent with Source="permission_prompt" and the
// awaiting_resolution / completed phase pair instead. Kept this cycle so
// existing harnesses can transition; consumers should treat both as the same
// signal. Will be removed in a future release.
type ApprovalEvent struct {
	Action      string   `json:"action"`
	Status      string   `json:"status"`
	ToolName    string   `json:"tool_name,omitempty"`
	Detail      string   `json:"detail,omitempty"`
	Command     string   `json:"command,omitempty"`
	Path        string   `json:"path,omitempty"`
	Patch       string   `json:"patch,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Prompt      string   `json:"prompt,omitempty"`
}

// ErrorEvent represents a harness-level error.
type ErrorEvent struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Retryable  bool   `json:"retryable,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
}

// ErrCodeBudgetExceeded is the ErrorEvent.Code bridge-server emits when a
// session's derived API spend reaches ManagedSession.MaxBudgetUSD. The
// error is bridge-originated, not harness-originated: no harness knows
// what the session's ceiling is. Not retryable — retrying spends more.
// Raise the ceiling (POST /sessions/{id}/config) to clear the halt.
const ErrCodeBudgetExceeded = "budget_exceeded"

// StateEvent represents a session state change.
type StateEvent struct {
	State    SessionState `json:"state"`
	Previous SessionState `json:"previous,omitempty"`
	Reason   string       `json:"reason,omitempty"`
}

// AgentState was a coarser UI-projection of session lifecycle (4 values).
//
// Deprecated: SessionState now carries the full UI vocabulary (13 values)
// that AgentState was projecting toward. Consumers should switch on
// SessionState directly via StateEvent. Type kept during the migration
// window so existing references compile; will be removed once
// llm-bridge-server stops emitting EventAgentState and consumers migrate.
type AgentState string

const (
	AgentStateIdle          AgentState = "idle"           // Deprecated: use SessionIdle
	AgentStateAwaitingInput AgentState = "awaiting_input" // Deprecated: use SessionAwaitingUser or SessionAwaitingPermission
	AgentStateToolRunning   AgentState = "tool_running"   // Deprecated: use SessionToolRunning or SessionModelGenerating
	AgentStateError         AgentState = "error"          // Deprecated: use SessionError
)

// AgentStateEvent is the body for EventAgentState.
//
// Deprecated: see AgentState above.
type AgentStateEvent struct {
	State    AgentState `json:"state"`
	Previous AgentState `json:"previous,omitempty"`
	Reason   string     `json:"reason,omitempty"` // free-form, e.g. "tool=Bash", "approval_required"
}

// UsageTotalEvent is the body for EventUsageTotal. Carries the running
// session totals, not a delta — emitted once after every ResultEvent
// fan-out. ContextTokens, ContextLimit and AutoCompactThresholdTokens on
// Usage are last-value-wins (state, not consumption); all other TokenUsage
// fields are summed.
type UsageTotalEvent struct {
	Usage TokenUsage `json:"usage"`          // cumulative across every result event in this session
	Cost  *Cost      `json:"cost,omitempty"` // sum where reported; nil until any priced turn lands
	Turns int        `json:"turns"`          // how many completed turns contributed
}

// APICallEvent is the body for EventAPICall — one upstream model API call
// observed by the harness. Per call, not per turn. Surfaces auxiliary
// calls (session-title generation, prompt suggestions) that are otherwise
// invisible to consumers reading turn-result aggregations only.
//
// QuerySource is harness-specific vocabulary discriminating user-driven
// vs auxiliary calls. For Claude Code (via OTel `api_request` events):
//
//	main, sdk                — main user-facing turn (-p / SDK mode)
//	repl_main_thread         — main user-facing turn (TUI mode)
//	agent:<kind>             — a subagent's call (agent:builtin:general-purpose,
//	                           agent:builtin:fork, agent:builtin:Explore, agent:custom)
//	compact                  — summarizing the conversation to shorten it
//	web_search_tool,
//	web_fetch_apply          — the model call inside a web search or web fetch
//	generate_session_title   — Haiku side-call to mint a session title
//	prompt_suggestion        — TUI-only side-call generating suggested next prompts
//	auxiliary                — other side-calls
//
// A subagent's call names the subagent the way every other frame of a subagent
// does, by Event.HarnessParentID. The event still belongs to the session whose
// process made the call: that session's total and spend ceiling cover its
// subagents, and the server reads the parent id off it to tell what each
// subagent cost (SessionCostEvent.IncludedInSessionID). Empty when the harness
// could not say which subagent a call was made for.
type APICallEvent struct {
	Model               string  `json:"model"`
	InputTokens         int     `json:"input_tokens"`
	OutputTokens        int     `json:"output_tokens"`
	CacheReadTokens     int     `json:"cache_read_tokens,omitempty"`
	CacheCreationTokens int     `json:"cache_creation_tokens,omitempty"`
	CostUSD             float64 `json:"cost_usd,omitempty"`
	DurationMS          int64   `json:"duration_ms,omitempty"`
	RequestID           string  `json:"request_id,omitempty"`
	QuerySource         string  `json:"query_source,omitempty"`
	Effort              string  `json:"effort,omitempty"`
	// ServiceTier is the speed the call ran at, when it was not the standard
	// one: the id of a HarnessModelServiceTier. A tier has its own price.
	ServiceTier string `json:"service_tier,omitempty"`
}

// APISpendTotalEvent is the body for EventAPISpendTotal — running
// session-cumulative spend across every EventAPICall observed. Derived
// by llm-bridge-server from the raw stream. Distinct from
// UsageTotalEvent (which sums per-turn EventResult.Usage); the delta
// between the two is the ambient overhead (auxiliary API calls that
// don't show up in turn results).
//
// ByModel and ByQuerySource are pre-aggregated breakdowns so the UI
// can render a single drill-down ("Opus $0.07 / Haiku $0.0004" and
// "main $0.07 / generate_session_title $0.0004 / prompt_suggestion
// $0.018") without re-walking the raw api_call event stream.
type APISpendTotalEvent struct {
	TotalUSD      float64            `json:"total_usd"`                 // cumulative USD across every api_call event
	Usage         TokenUsage         `json:"usage"`                     // cumulative token counts (summed field-by-field)
	Calls         int                `json:"calls"`                     // how many api_call events contributed
	ByModel       map[string]float64 `json:"by_model,omitempty"`        // USD per model (key = APICallEvent.Model)
	ByQuerySource map[string]float64 `json:"by_query_source,omitempty"` // USD per query_source (e.g. main, generate_session_title, prompt_suggestion)
}

// SessionCostEvent is the body for EventSessionCost — the session's best
// estimate of what it has cost so far, derived by llm-bridge-server from the
// two figures a harness reports.
//
// Both figures are the harness's own price-table estimate, and each misses
// different spending. Per-turn result costs miss model calls in a turn that
// never reached a result (aborted, interrupted, timed out). Per-call spend
// (EventAPISpendTotal) misses calls whose telemetry was not exported before
// the process ended. Each is a lower bound, so for each harness process the
// larger of the two is taken, and processes are summed. Measured over 285 Claude
// Code sessions on 2026-09-16: 218 agreed within 2 %, 29 had results higher, 38
// had calls higher.
//
// Within a process the two are not combined turn by turn: a turn's last call is
// reported about a second AFTER its result, so "results plus calls since the last
// result" counts that call twice.
//
// TotalUSD is that estimate, never lower than a previous one for the same
// session. APISpendUSD and TurnResultUSD are the two inputs, session-cumulative,
// for a reader who wants to see why.
//
// TotalACU is the session's per-turn result ACUs (Cost.ACU) summed over every
// harness process, for a harness that bills in ACUs; it never goes down.
//
// IncludedInSessionID is the bridge session id of the session whose own cost
// already holds all of this one's. The server sets it on a harness subagent's
// cost: the subagent ran inside its parent's process, its model calls count
// toward the parent's total and the parent's spend ceiling, and this event
// says which part of that total was the subagent's. Whoever adds up costs
// across sessions must leave out an event that carries it, or count that money
// twice. Empty for a session whose cost is its own.
type SessionCostEvent struct {
	TotalUSD            float64 `json:"total_usd"`
	APISpendUSD         float64 `json:"api_spend_usd"`
	TurnResultUSD       float64 `json:"turn_result_usd"`
	TotalACU            float64 `json:"total_acu,omitempty"`
	IncludedInSessionID string  `json:"included_in_session_id,omitempty"`
}

// TurnCompleteEvent is the body for EventTurnComplete. Emitted once per
// turn, immediately after the terminating ResultEvent (or ErrorEvent for
// error-terminated turns) is fanned out. TurnID matches the originating
// user_message's turn_id.
type TurnCompleteEvent struct {
	TurnID       string        `json:"turn_id"`                 // matches the originating user_message's turn_id
	FinalMessage string        `json:"final_message,omitempty"` // last assistant text in the turn (from ResultEvent.Text)
	ToolCalls    []ToolSummary `json:"tool_calls,omitempty"`    // every tool_call/tool_result pair seen in this turn
	UsageDelta   TokenUsage    `json:"usage_delta"`             // this turn's contribution
	Cost         *Cost         `json:"cost,omitempty"`
	DurationMS   int64         `json:"duration_ms"` // wall-clock from user_message → result
	IsError      bool          `json:"is_error,omitempty"`
	ErrorMessage string        `json:"error_message,omitempty"`
}

// SessionInfo describes what the harness knows about its session at start:
// the system prompt it was configured with, the working directory, and the
// tools / slash commands / sub-agents / MCP servers the underlying agent
// reports as available. Emitted by the harness as an EventSessionInfo after
// the agent's initial handshake, and persisted on ManagedSession so it can
// be retrieved via GET /sessions/{id} without replaying events.
type SessionInfo struct {
	SystemPrompt       string `json:"system_prompt,omitempty"`
	AppendSystemPrompt string `json:"append_system_prompt,omitempty"`
	WorkingDir         string `json:"working_dir,omitempty"`
	Model              string `json:"model,omitempty"`
	PermissionMode     string `json:"permission_mode,omitempty"`
	// Effort is the reasoning effort the agent reports it is running at —
	// its own resolved value, so it names the level even when nothing set
	// one and the agent chose its default. Empty when the agent does not
	// report one. Claude Code reports it through get_settings, so the
	// claudecode harness emits a fresh SessionInfo after each effort change.
	Effort        string          `json:"effort,omitempty"`
	Tools         []ToolInfo      `json:"tools,omitempty"`
	SlashCommands []string        `json:"slash_commands,omitempty"`
	Agents        []string        `json:"agents,omitempty"`
	Skills        []string        `json:"skills,omitempty"`
	MCPServers    []MCPServerInfo `json:"mcp_servers,omitempty"`
}

// ToolInfo names a tool the agent has available. Description is optional —
// the harness only reports what the underlying agent exposes; the UI may
// enrich with its own descriptions.
type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// MCPServerInfo describes an MCP server connection reported by the agent.
type MCPServerInfo struct {
	Name   string `json:"name"`
	Status string `json:"status,omitempty"`
}

// HookEvent.Source discriminates the emission origin. The value determines
// which resolution protocol applies and which UI surface renders the event.
const (
	// HookSourceHook is the default — harness-native or bridge-registered
	// hook observations. Empty Source is treated as this value.
	HookSourceHook = "hook"

	// HookSourcePermission is a permission-gate consultation: the harness
	// is asking whether a tool call may proceed. Bypass toggles and
	// permission-store rules apply. UI renders an allow/deny card.
	HookSourcePermission = "permission_prompt"

	// HookSourceUserInput is a structured user-input solicitation (e.g.
	// Claude Code's AskUserQuestion tool, ACP's elicitation/create). The
	// model is asking the human a question — the "allow" path carries the
	// answers in UpdatedInput, so bypass/auto-allow does not apply and
	// the request always parks for human resolution. UI renders a form.
	HookSourceUserInput = "user_input"
)

// HookEvent records a harness hook lifecycle event.
//
// Four sources produce HookEvents, discriminated by Source / HookID:
//
//  1. Harness-native observation (Source empty or "hook", HookID empty) — the
//     underlying harness emits its own hook lifecycle notifications (e.g.
//     Claude Code with --include-hook-events) and the bridge translates them.
//     The bridge has no control over these hooks.
//  2. Bridge-registered invocation (Source empty or "hook", HookID set) — a
//     hook registered with the hook-store fires via the harness's native
//     mechanism, which shells out to the bridge server's /hooks/exec/{id}
//     endpoint.
//  3. Permission-prompt invocation (Source="permission_prompt") — the harness
//     wired a permission-prompt callback (e.g. Claude Code's
//     --permission-prompt-tool MCP server) and is consulting the bridge for a
//     tool-use decision. Functionally a synthetic PreToolUse hook whose
//     resolver is human (or shell or auto) per the bridge's settings.
//  4. User-input solicitation (Source="user_input") — the model is asking the
//     human a structured question (Claude Code's AskUserQuestion tool,
//     ACP's elicitation/create — capability-gated behind elicitation.form or
//     elicitation.url, and implemented by none of the four ACP clients
//     surveyed in docs/plans/ACP-SURFACE.md). The "allow" verdict carries the answers in
//     UpdatedInput; deny surfaces the model-visible "user declined" branch.
//     Bypass/auto-allow does not apply — these always park for a human.
//
// Input and Output are raw JSON, passed through in the underlying harness's
// native dialect (e.g. Claude Code's stdin/stdout hook protocol). Layers are
// transparent: no translation into a neutral schema.
type HookEvent struct {
	// Event names the hook lifecycle point (e.g. "PreToolUse", "PostToolUse",
	// "UserPromptSubmit"). Values match the underlying harness's native event
	// names — no rewriting.
	Event string `json:"event"`

	// Matcher is the harness-native matcher that selected this hook (for
	// Claude Code: the tool-name pattern like "Bash" or "Edit|Write"). Empty
	// when the hook applies to all events of its type or when the harness
	// does not expose a matcher concept.
	Matcher string `json:"matcher,omitempty"`

	// ToolName is the tool the hook fired against, when applicable
	// (PreToolUse, PostToolUse). Empty for non-tool-scoped events.
	ToolName string `json:"tool_name,omitempty"`

	// HookID is the bridge-registry id of the hook, when the event came from
	// a hook registered with the bridge's hook-store. Empty for harness-native
	// (observation-only) hooks that the bridge did not register.
	HookID string `json:"hook_id,omitempty"`

	// Source discriminates the emission origin: "hook" (harness-native or
	// bridge-registered hook; default when empty), "permission_prompt"
	// (harness's permission-prompt callback), or "user_input" (structured
	// user-input solicitation; see HookSourceUserInput). Determines which
	// decision protocol applies on resolution and which UI surface renders.
	Source string `json:"source,omitempty"`

	// Phase is the lifecycle point: "started", "progress", "completed", or
	// "awaiting_resolution". Most hook invocations produce a "started" and a
	// "completed" event; long-running hooks may emit "progress" between.
	// Hooks that defer to a human resolver (or any out-of-band resolver)
	// emit "awaiting_resolution" between "started" and "completed" — the
	// matching "completed" event carries Resolution and shares RequestID.
	Phase string `json:"phase"`

	// RequestID correlates an awaiting_resolution event with its eventual
	// completed event. Set on phase="awaiting_resolution" and on the matching
	// phase="completed" emitted once the resolver decides. Empty for hooks
	// that complete synchronously without an external resolver.
	RequestID string `json:"request_id,omitempty"`

	// Input is the raw JSON the harness passed to the hook (stdin payload for
	// Claude Code; tool input JSON for permission-prompt). Populated on
	// Phase="started" and Phase="awaiting_resolution". Pass-through.
	Input json.RawMessage `json:"input,omitempty"`

	// Output is the raw JSON the hook returned to the harness (stdout payload
	// for Claude Code). Populated on Phase="completed". Pass-through.
	Output json.RawMessage `json:"output,omitempty"`

	// Decision summarizes the hook's effect on the tool call when the harness
	// surfaces one (e.g. Claude Code's "allow", "deny", "modify", "continue").
	// Empty when the harness does not report a decision.
	Decision string `json:"decision,omitempty"`

	// Resolution captures how an awaiting_resolution hook was resolved.
	// Populated on Phase="completed" when a prior awaiting_resolution event
	// existed for the same RequestID. Nil for hooks that completed without
	// going through awaiting_resolution.
	Resolution *HookResolution `json:"resolution,omitempty"`

	// ExitCode is the exit status of the hook command when the harness
	// reports one (Claude Code does, on Phase="completed").
	ExitCode int `json:"exit_code,omitempty"`

	// DurationMS is the wall-clock time the hook took to run. Populated on
	// Phase="completed" when the harness reports timing.
	DurationMS int64 `json:"duration_ms,omitempty"`

	// Error is a non-empty message when the hook failed to execute or
	// returned malformed output. An errored hook may still carry Output if
	// the harness produced something before failing.
	Error string `json:"error,omitempty"`
}

// HookResolution captures the decision that closed an awaiting_resolution hook.
type HookResolution struct {
	// Behavior is "allow" or "deny". Required.
	Behavior string `json:"behavior"`

	// UpdatedInput, if non-nil, is the input the harness should run instead
	// of the original Input. Only meaningful for permission-prompt-style
	// hooks where the underlying harness supports input substitution
	// (e.g. Claude Code's permission-prompt-tool returning updatedInput).
	UpdatedInput json.RawMessage `json:"updated_input,omitempty"`

	// Message is an optional explanation forwarded to the harness (and shown
	// alongside denied calls in the UI).
	Message string `json:"message,omitempty"`

	// ResolvedBy identifies the resolver that decided: "user", "shell:<cmd>",
	// "auto", "allow_always". Informational; consumers should not branch on
	// it for correctness.
	ResolvedBy string `json:"resolved_by,omitempty"`
}
