package msg

import "time"

// PlacementNeed names something a session needs from the machine it runs on.
// A caller that creates a session without naming an instance may list needs
// in CreateSessionRequest.PlacementNeeds, and the server then starts the
// session only on a machine that meets every one of them.
type PlacementNeed string

const (
	// PlacementNeedRust: the session builds or tests Rust, so the machine
	// must have cargo on the PATH a login shell sees.
	PlacementNeedRust PlacementNeed = "rust"
	// PlacementNeedGPU: the session runs work on an NVIDIA GPU through CUDA,
	// so the machine must have one with a working driver (nvidia-smi answers).
	PlacementNeedGPU PlacementNeed = "gpu"
	// PlacementNeedLargeMemory: the session runs one job that holds several
	// gigabytes at once (a model, a mesh fit, a big data set), so the machine
	// must have at least PlacementLargeMemoryBytes free when it is placed.
	PlacementNeedLargeMemory PlacementNeed = "large_memory"
	// PlacementNeedServerMachine: the session works with what only the
	// server's own machine holds (its repositories and their deploys, files
	// in its home folder, the services and containers that run beside the
	// server), so it runs there. On any machine a session reaches the
	// server's own routes; this need is for everything else.
	PlacementNeedServerMachine PlacementNeed = "server_machine"
)

// PlacementLargeMemoryBytes is how much free memory a machine must report to
// take a session that needs PlacementNeedLargeMemory: 8 GiB.
const PlacementLargeMemoryBytes int64 = 8 << 30

// PlacementNeedDescription is one entry of the need vocabulary as a client
// reads it.
type PlacementNeedDescription struct {
	Need    PlacementNeed `json:"need"`
	Summary string        `json:"summary"`
}

// PlacementNeeds is the whole vocabulary. It is the one list: the server
// serves it, checks a create request against it, and a client builds its
// choices from it.
func PlacementNeeds() []PlacementNeedDescription {
	return []PlacementNeedDescription{
		{PlacementNeedRust, "builds or tests Rust: the machine must have cargo"},
		{PlacementNeedGPU, "runs work on an NVIDIA GPU: the machine must have one with a working driver"},
		{PlacementNeedLargeMemory, "runs a job that holds several gigabytes at once: the machine must have at least 8 GiB free"},
		{PlacementNeedServerMachine, "works with the server machine's repositories, deploys, files or the services beside the server: it runs on the server's own machine"},
	}
}

// ValidPlacementNeed reports whether need is on PlacementNeeds.
func ValidPlacementNeed(need PlacementNeed) bool {
	for _, described := range PlacementNeeds() {
		if described.Need == need {
			return true
		}
	}
	return false
}

// Who decided where a session runs.
const (
	// PlacementDecidedByCaller: the create request named the instance.
	PlacementDecidedByCaller = "caller"
	// PlacementDecidedByServer: the request named none, and the server chose.
	PlacementDecidedByServer = "server"
	// PlacementDecidedByFirstMessage: the request asked to be placed by its
	// first message, and the server chose from what a model read it to need.
	PlacementDecidedByFirstMessage = "first_message"
)

// SessionPlacement records where a session was started and why. The server
// writes one when it creates a session and changes it only once, for a
// session placed by its first message, before its harness first starts: a
// session's harness keeps its history on the machine it ran on, so a session
// resumes where it was placed.
type SessionPlacement struct {
	SessionID  string `json:"session_id"`
	InstanceID string `json:"instance_id"`
	MachineID  string `json:"machine_id"`
	// MachineName is for display only, as it was when the session was placed.
	MachineName string          `json:"machine_name"`
	Needs       []PlacementNeed `json:"needs"`
	DecidedBy   string          `json:"decided_by"`
	// Reason is one plain sentence a person can read.
	Reason string `json:"reason"`
	// Candidates are the machines the server weighed, each with why it was
	// or was not taken. Empty when the caller named the instance.
	Candidates []PlacementCandidate `json:"candidates"`
	DecidedAt  time.Time            `json:"decided_at"`
	// AwaitingFirstMessage is true while a session created with
	// PlaceByFirstMessage holds its first place and waits for the message
	// that decides where it runs.
	AwaitingFirstMessage bool `json:"awaiting_first_message,omitempty"`
	// Repositories are the repo-store repositories a first message was read
	// to work on, the one the work is mainly about first, each with its home
	// machine. The first one's home decides where the session runs.
	Repositories []PlacementRepository `json:"repositories,omitempty"`
	// RelatedSessions are open chats a first message was read to continue
	// or to overlap, each with the machine it runs on.
	RelatedSessions []PlacementRelatedSession `json:"related_sessions,omitempty"`
	// AwayFromHome is true when the main repository's home machine could not
	// take the session and it runs on another machine, whose copy of the
	// repository may differ from the home's.
	AwayFromHome bool `json:"away_from_home,omitempty"`
	// NoteForAgent is what the session's agent is told about where it runs:
	// that it is away from its repository's home, and which open chats work
	// on the same thing. The server gives it to the harness with the host
	// prompt at every start. Empty when there is nothing to tell.
	NoteForAgent string `json:"note_for_agent,omitempty"`
}

// PlacementRepository is one repository a first message works on.
type PlacementRepository struct {
	// RepoID is repo-store's id.
	RepoID int64 `json:"repo_id"`
	// Name is for display only.
	Name string `json:"name"`
	// HomeMachineID is the machine its sessions run on: repo-store's home
	// machine, or this server's own machine when the repository names none.
	HomeMachineID string `json:"home_machine_id"`
	// HomeMachineName is for display only.
	HomeMachineName string `json:"home_machine_name"`
}

// PlacementRelatedSession is one open chat a first message continues or
// overlaps.
type PlacementRelatedSession struct {
	SessionID   string `json:"session_id"`
	MachineID   string `json:"machine_id"`
	MachineName string `json:"machine_name"`
	// Goal is the chat's brief as it was when the session was placed, for
	// display only.
	Goal string `json:"goal"`
}

// PlacementCandidate is one machine the server weighed for a session.
type PlacementCandidate struct {
	MachineID   string `json:"machine_id"`
	MachineName string `json:"machine_name"`
	InstanceID  string `json:"instance_id,omitempty"`
	// Eligible is false when the machine could not take the session at all;
	// Reason then says why.
	Eligible bool   `json:"eligible"`
	Reason   string `json:"reason"`
	// AvailableMemoryBytes is the machine's free memory at its newest reading
	// (0 when there is none), and Sessions how many harness processes the
	// server was running there.
	AvailableMemoryBytes int64 `json:"available_memory_bytes"`
	Sessions             int   `json:"sessions"`
}
