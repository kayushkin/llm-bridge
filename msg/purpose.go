package msg

import "sort"

// Session purpose registry.
//
// Purpose answers "what is this session for". It is a short slug from a
// known list, not a description — a session doing browser verification has
// purpose "delegate", and what it verified belongs in the display name.
// Free text here is the failure this registry exists to catch: it fills the
// column with one-off strings nobody can group, filter, or file.
//
// Each entry pins the type a session with that purpose must have, the
// origins expected to create it, and the sidebar folder it files into. That
// makes three questions answerable in code rather than by reading the table:
// is this purpose known, does its type agree with it, and where does it go.
//
// Adding a purpose means adding an entry here. That is the whole point: the
// list is short, reviewed, and in one file, so a new slug is a deliberate
// act rather than a typo that survives because nothing checked it.

// PurposeSpec describes one known session purpose.
type PurposeSpec struct {
	// Name is the slug stored in the session's purpose column.
	Name string

	// Type is the session type this purpose implies. A create request whose
	// declared type disagrees is a mistake by one side or the other, and the
	// server reports the disagreement rather than picking a winner.
	Type SessionType

	// Origins lists the services expected to create sessions with this
	// purpose. Empty means any origin is plausible. This is advisory — an
	// unexpected origin is worth surfacing, not worth a 400, because a new
	// caller adopting an existing purpose is normal and good.
	Origins []string

	// Folder is the sidebar folder a new session files into, or empty to
	// leave it unfiled. Replaces the LLMBRIDGE_SOURCE_FOLDERS env map, which
	// held the same data in a second place and drifted from it.
	Folder string

	// Summary is one line on what this kind of session does.
	Summary string

	// SupersededBy names the canonical purpose when this slug is a spelling
	// that got used before the list existed. Empty for current purposes.
	// Sessions keep the slug they were created with; the server resolves
	// through this field when it needs the canonical one.
	SupersededBy string

	// SurfacesQuestions says whether an unattended session with this purpose
	// may put a question in front of a person instead of being denied one.
	//
	// It is the split between two kinds of autonomous session. A nightly
	// backlog worker or a healthcheck responder has nobody to ask and nowhere
	// to ask it, so its AskUserQuestion is denied and its turn-ends are not
	// classified — a signal raised there is a row nobody reads, minted at the
	// cost of a model call. A session working a kanban card has both: the
	// question lands on the card, where the person on the ticket answers it,
	// and the answer comes back as the session's next message.
	//
	// Surfacing is not the same as blocking. A question from such a session is
	// first triaged by a cheap model: a sign-off ("shall I proceed?") is
	// answered on the spot and the session continues; only a question that
	// genuinely needs the person's or the customer's input reaches the card.
	// Whether a question is surfaced is decided here, per purpose; what
	// happens to it afterwards is the server's business.
	SurfacesQuestions bool

	// TitledFromTranscript says whether the server replaces a session's
	// first-message name with a short title a model writes from its turns.
	// It is for sessions a person reads in the sidebar as a conversation: a
	// chat, a herald. An autonomous run started from one prompt — a backlog
	// worker, a delegate — already carries that prompt as its name, and
	// titling every one would cost a model call per run for nothing.
	TitledFromTranscript bool

	// CarriesAPersonsOwnWords says whether the user messages of a top-level
	// session with this purpose, started by one of its Origins, are what a
	// person typed or said, rather than text a program wrote. A chat and a
	// voice session are; a delegate's prompt is its manager's. Other
	// services start sessions of the same purpose for their own ends (a bot
	// account's chat, the orchestrator's home chat), which is why the origin
	// must be one of Origins: read it through SessionCarriesAPersonsOwnWords.
	CarriesAPersonsOwnWords bool

	// PersonsWordsArriveUnstamped says the person's words reach a session of
	// this purpose through a service that sends them as itself, so the
	// server records no sender on them: voice-intake sends what a person
	// said to a phone or a watch with its own credential. In such a session
	// a message with no sender is the person's unless its text shows a
	// program wrote it. In any other, a message with no sender is a
	// program's once the server stamps the sender of every message a person
	// sends.
	PersonsWordsArriveUnstamped bool
}

// purposeSpecs is the registry. Keep it sorted by name.
var purposeSpecs = []PurposeSpec{
	{
		Name:    PurposeAutoworker,
		Type:    SessionTypeAutonomous,
		Origins: []string{"scheduler"},
		Folder:  "Scheduled",
		Summary: "Nightly todo-worker run against the noteboard backlog.",
	},
	{
		Name:    PurposeChat,
		Type:    SessionTypeInteractive,
		Origins: []string{"frontend", "frontend-dash", "llm-bridge-tui"},
		Summary: "A human talking to a harness through a frontend.",

		TitledFromTranscript:    true,
		CarriesAPersonsOwnWords: true,
	},
	{
		Name:    PurposeClassifier,
		Type:    SessionTypeSystem,
		Origins: []string{"scheduler"},
		Folder:  "Scheduled",
		Summary: "Kanban classifier turning live sessions into board cards.",
	},
	{
		Name: PurposeConformance,
		Type: SessionTypeSystem,
		// The bridge runs these, but a probe that leaked into the harness's
		// own history is re-found by discovery, which records itself as the
		// origin because it is what created the row. All four are true
		// origins for a conformance session.
		//
		// This list used to end at the adapters, on the since-corrected
		// belief that a re-found probe was attributed to the adapter that
		// found it. It is not, and has not been since discovery started
		// classifying its imports honestly.
		Origins: []string{"llm-bridge-server", "llm-bridge-claudecode", "llm-bridge-codex", OriginDiscovery},
		Folder:  "Conformance",
		Summary: "Harness conformance probe run by the bridge itself.",
	},
	{
		Name:    PurposeDelegate,
		Type:    SessionTypeAutonomous,
		Origins: []string{"bridge-agent"},
		Summary: "One-shot run launched by the bridge-agent CLI.",
	},
	{
		Name:    PurposeDiscovered,
		Type:    SessionTypeExternal,
		Origins: []string{OriginDiscovery},
		Folder:  "Discovered",
		Summary: "Ran outside the bridge; imported from the harness's on-disk history.",
	},
	{
		Name:    PurposeDispatcher,
		Type:    SessionTypeAutonomous,
		Origins: []string{"scheduler"},
		Folder:  "Scheduled",
		Summary: "Kanban dispatcher reviving or starting work for a card.",
		// The one autonomous kind with a person behind it: the card. A question
		// raised here has a place to land and someone to answer it.
		SurfacesQuestions: true,
	},
	{
		Name:    PurposeE2E,
		Type:    SessionTypeSystem,
		Origins: []string{"e2e-smoke", "e2e-claude", "e2e-subagent"},
		Folder:  "Conformance",
		Summary: "End-to-end test script exercising the bridge.",
	},
	{
		Name:    PurposeExtraction,
		Type:    SessionTypeAutonomous,
		Origins: []string{"marginalia"},
		Summary: "Marginalia pulling facts and relations out of a document.",
	},
	{
		Name:    PurposeHarnessWatch,
		Type:    SessionTypeAutonomous,
		Origins: []string{"inber", "harness-watch.sh"},
		Folder:  "Scheduled",
		Summary: "Scheduled check that each harness still answers.",
	},
	{
		Name:    PurposeHealthcheck,
		Type:    SessionTypeAutonomous,
		Origins: []string{"healthcheck"},
		Folder:  "Scheduled",
		Summary: "Agent spawned to act on a failing resource or service alert.",
	},
	{
		Name:    PurposeHerald,
		Type:    SessionTypeHerald,
		Origins: []string{"ask"},
		Summary: "Question or alert an agent is relaying to the user.",

		TitledFromTranscript: true,
	},
	{
		Name:         "kanban-dispatcher",
		Type:         SessionTypeAutonomous,
		Origins:      []string{"scheduler"},
		Folder:       "Scheduled",
		Summary:      "Older spelling of dispatcher.",
		SupersededBy: PurposeDispatcher,
	},
	{
		Name: PurposeOneshot,
		// External for the same reason discovered is: the bridge did not run
		// the session, it found the transcript afterwards. That keeps these
		// out of the default sidebar, which hides external sessions, while
		// every one of them stays stored and counted.
		Type: SessionTypeExternal,
		// Discovery is the only thing that creates these rows. The harness's
		// oneshot mode is stateless and registers no session; the transcript
		// Claude Code leaves behind is what discovery imports.
		Origins: []string{OriginDiscovery},
		Folder:  "Oneshot",
		Summary: "Stateless model call made through a harness's oneshot mode (classifiers, generators); imported from its transcript.",
	},
	{
		Name:    PurposeRenamer,
		Type:    SessionTypeSystem,
		Origins: []string{"llm-bridge-server"},
		Folder:  "Auto-rename",
		Summary: "Meta-agent that names a session from its first turn.",
	},
	{
		Name:         "scheduler",
		Type:         SessionTypeAutonomous,
		Origins:      []string{"scheduler"},
		Folder:       "Scheduled",
		Summary:      "Older spelling of scheduled-task.",
		SupersededBy: PurposeScheduledTask,
	},
	{
		Name:    PurposeScheduledTask,
		Type:    SessionTypeAutonomous,
		Origins: []string{"scheduler"},
		Folder:  "Scheduled",
		Summary: "Agent-type cron job fired by the scheduler.",
	},
	{
		Name:    PurposeScoper,
		Type:    SessionTypeSystem,
		Origins: []string{"scheduler"},
		Folder:  "Scheduled",
		Summary: "Decomposes a goal card into sub-cards.",
	},
	{
		Name:    PurposeSessionAction,
		Type:    SessionTypeAutonomous,
		Origins: []string{"llm-bridge-server"},
		Summary: "Background agent a chat button started; its final reply shows under the button.",
	},
	{
		Name: PurposeSubagent,
		Type: SessionTypeSystem,
		// Discovery belongs here for the same reason it belongs on
		// conformance: a subagent is recognizable from the on-disk rollout
		// layout, so one that ran before the bridge saw its parent is
		// imported with this purpose and an origin of "discovery".
		Origins: []string{"llm-bridge-claudecode", "llm-bridge-codex", OriginDiscovery},
		Folder:  "Subagents",
		Summary: "Subagent spawned by a parent harness through its Task tool.",
	},
	{
		Name:    PurposeVoice,
		Type:    SessionTypeInteractive,
		Origins: []string{"voice-intake"},
		Summary: "A person talking to a harness by voice, from a phone or a watch.",

		CarriesAPersonsOwnWords:     true,
		PersonsWordsArriveUnstamped: true,
	},
	{
		Name:    PurposeWorkflowSubagent,
		Type:    SessionTypeSystem,
		Origins: []string{"llm-bridge-claudecode"},
		Folder:  "Subagents",
		Summary: "Subagent spawned by a parent harness through its Workflow tool.",
	},
}

// Known purpose slugs. Use these constants rather than string literals so a
// rename is a compile error at every call site instead of a silent miss.
const (
	PurposeAutoworker       = "autoworker"
	PurposeChat             = "chat"
	PurposeClassifier       = "classifier"
	PurposeConformance      = "conformance"
	PurposeDelegate         = "delegate"
	PurposeDiscovered       = "discovered"
	PurposeDispatcher       = "dispatcher"
	PurposeE2E              = "e2e"
	PurposeExtraction       = "extraction"
	PurposeHarnessWatch     = "harness-watch"
	PurposeHealthcheck      = "healthcheck"
	PurposeHerald           = "herald"
	PurposeOneshot          = "oneshot"
	PurposeRenamer          = "renamer"
	PurposeScheduledTask    = "scheduled-task"
	PurposeScoper           = "scoper"
	PurposeSessionAction    = "session-action"
	PurposeSubagent         = "subagent"
	PurposeVoice            = "voice"
	PurposeWorkflowSubagent = "workflow-subagent"
)

// OriginDiscovery is the origin written for sessions the bridge imported from
// a harness's on-disk history rather than created. It is deliberately not the
// adapter's name: the adapter found the session, and origin means who made it.
const OriginDiscovery = "discovery"

var purposeByName = func() map[string]PurposeSpec {
	m := make(map[string]PurposeSpec, len(purposeSpecs))
	for _, p := range purposeSpecs {
		m[p.Name] = p
	}
	return m
}()

// LookupPurpose returns the spec for a purpose slug. The second result is
// false for anything not in the registry, which is the caller's signal to
// flag the value rather than to reject it — see ClassifyPurpose.
func LookupPurpose(name string) (PurposeSpec, bool) {
	p, ok := purposeByName[name]
	return p, ok
}

// CanonicalPurpose resolves a superseded slug to its current spelling and
// returns anything else unchanged, including unknown values.
func CanonicalPurpose(name string) string {
	if p, ok := purposeByName[name]; ok && p.SupersededBy != "" {
		return p.SupersededBy
	}
	return name
}

// PurposeSurfacesQuestions reports whether a session with this purpose may
// surface a question to a person. Superseded spellings answer as their
// replacement, so a session created under an old slug is not silently muted.
// Unknown purposes answer false: a purpose the registry has never heard of
// has not been given anywhere for a question to land.
func PurposeSurfacesQuestions(name string) bool {
	p, ok := purposeByName[CanonicalPurpose(name)]
	return ok && p.SurfacesQuestions
}

// PurposeTitledFromTranscript reports whether a session with this purpose
// gets a title written from its transcript. Superseded spellings answer as
// their replacement. Unknown purposes answer false.
func PurposeTitledFromTranscript(name string) bool {
	p, ok := purposeByName[CanonicalPurpose(name)]
	return ok && p.TitledFromTranscript
}

// SessionCarriesAPersonsOwnWords reports whether the user messages of a
// session with this purpose and origin are a person's own words: its purpose
// says so and one of the purpose's Origins started it. Superseded spellings
// answer as their replacement. Unknown purposes answer false.
func SessionCarriesAPersonsOwnWords(purpose, origin string) bool {
	p, ok := purposeByName[CanonicalPurpose(purpose)]
	if !ok || !p.CarriesAPersonsOwnWords {
		return false
	}
	for _, expected := range p.Origins {
		if expected == origin {
			return true
		}
	}
	return false
}

// PurposePersonsWordsArriveUnstamped reports whether a person's words reach
// a session of this purpose with no sender recorded. Superseded spellings
// answer as their replacement. Unknown purposes answer false.
func PurposePersonsWordsArriveUnstamped(name string) bool {
	p, ok := purposeByName[CanonicalPurpose(name)]
	return ok && p.PersonsWordsArriveUnstamped
}

// KnownPurposes returns every registered spec, sorted by name. Superseded
// entries are included; filter on SupersededBy to list only current ones.
func KnownPurposes() []PurposeSpec {
	out := make([]PurposeSpec, len(purposeSpecs))
	copy(out, purposeSpecs)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// FolderForPurpose returns the sidebar folder a purpose files into, or empty
// for none. Unknown purposes file nowhere, which leaves them visible in the
// unfiled list rather than tucked into a folder under a name nobody chose.
func FolderForPurpose(name string) string {
	if p, ok := purposeByName[name]; ok {
		return p.Folder
	}
	return ""
}

// PurposeProblem is one disagreement between a session's declared
// classification and the registry.
type PurposeProblem struct {
	// Kind is one of: "unknown-purpose", "superseded-purpose",
	// "type-mismatch", "unexpected-origin", "missing-purpose".
	Kind string `json:"kind"`
	// Detail explains the disagreement in one sentence.
	Detail string `json:"detail"`
	// Want is the value the registry expects, where there is one.
	Want string `json:"want,omitempty"`
	// Got is the value that arrived.
	Got string `json:"got,omitempty"`
}

// ClassifyPurpose checks a (type, purpose, origin) triple against the
// registry and returns every disagreement it finds. An empty result means
// the triple is coherent.
//
// This reports rather than decides. None of these problems is grounds for
// refusing a session on its own: a new caller adopting an existing purpose,
// or an existing caller adopting a new one, both look like problems here and
// both are fine. The server rejects only what it cannot store honestly — an
// unknown type or a missing origin — and leaves the rest to the guard that
// reads these problems on a schedule.
func ClassifyPurpose(t SessionType, purpose, origin string) []PurposeProblem {
	var out []PurposeProblem

	if purpose == "" {
		return append(out, PurposeProblem{
			Kind:   "missing-purpose",
			Detail: "session declares no purpose, so it cannot be grouped or filed",
		})
	}

	spec, ok := LookupPurpose(purpose)
	if !ok {
		return append(out, PurposeProblem{
			Kind:   "unknown-purpose",
			Detail: "purpose is not in the registry; add it to msg/purpose.go or use an existing slug",
			Got:    purpose,
		})
	}

	if spec.SupersededBy != "" {
		out = append(out, PurposeProblem{
			Kind:   "superseded-purpose",
			Detail: "purpose has a current spelling",
			Want:   spec.SupersededBy,
			Got:    purpose,
		})
	}

	if t != spec.Type {
		out = append(out, PurposeProblem{
			Kind:   "type-mismatch",
			Detail: "declared type disagrees with the type this purpose implies",
			Want:   string(spec.Type),
			Got:    string(t),
		})
	}

	if len(spec.Origins) > 0 && origin != "" {
		known := false
		for _, o := range spec.Origins {
			if o == origin {
				known = true
				break
			}
		}
		if !known {
			out = append(out, PurposeProblem{
				Kind:   "unexpected-origin",
				Detail: "origin is not one the registry associates with this purpose",
				Got:    origin,
			})
		}
	}

	return out
}
