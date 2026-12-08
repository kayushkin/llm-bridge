package msg

import "time"

// Repository copies: each machine that runs sessions reads every git work
// tree directly under its repositories folder (~/repos) and reports what it
// found, so a person can see, per repository, where each machine's copy has
// drifted: its branch, commits not pushed, files not committed. A runner
// sends its report over its connection; llm-bridge-server reads its own
// machine the same way. GET /machines/repository-copies answers the latest
// report of every machine.

// RepositoryCopy is one git work tree on one machine, as that machine last
// read it. A linked worktree is a copy of its own.
type RepositoryCopy struct {
	// Path is the work tree's folder on its machine.
	Path string `json:"path"`
	// OriginRemoteURL is the URL of the remote named origin as git reports
	// it; empty when the copy has no origin.
	OriginRemoteURL string `json:"origin_remote_url"`
	// RepoID is repo-store's id of the repository whose remote matches
	// OriginRemoteURL, 0 when none does. The server fills it each time it
	// answers, so a repository added to repo-store later matches old
	// reports; a machine always sends 0.
	RepoID int64 `json:"repo_id"`
	// Branch is the checked-out branch; empty when HEAD is detached.
	Branch string `json:"branch"`
	// HeadCommit is the full id of the commit HEAD points at; empty in a
	// repository with no commits yet.
	HeadCommit string `json:"head_commit"`
	// UpstreamRef is the branch's upstream as git names it ("origin/main");
	// empty when the branch has none.
	UpstreamRef string `json:"upstream_ref"`
	// CommitsAheadOfUpstream and CommitsBehindUpstream count commits against
	// the upstream as last fetched; the machine does not fetch. Both are
	// absent when there is no upstream, or when the upstream ref is not in the
	// copy (its branch was deleted on the remote, or never fetched), since
	// nothing can be counted then.
	CommitsAheadOfUpstream *int `json:"commits_ahead_of_upstream,omitempty"`
	CommitsBehindUpstream  *int `json:"commits_behind_upstream,omitempty"`
	// UncommittedFileCount counts files that differ from HEAD, staged or
	// not, and untracked files that are not ignored.
	UncommittedFileCount int `json:"uncommitted_file_count"`
	// LastCommitAt is when HEAD's commit was committed; absent with no
	// commits.
	LastCommitAt *time.Time `json:"last_commit_at,omitempty"`
	// ReadError says what failed while reading this copy. The fields before
	// it hold whatever was read before the failure.
	ReadError string `json:"read_error,omitempty"`
}

// RepositoryCopiesReport is one machine's reading of its repositories
// folder: what a runner sends and what the server keeps, the latest per
// machine.
type RepositoryCopiesReport struct {
	// RepositoriesFolder is the folder the machine read.
	RepositoriesFolder string `json:"repositories_folder"`
	// ReadAt is when the machine finished reading it.
	ReadAt time.Time `json:"read_at"`
	// Copies are the git work trees directly inside the folder, by path.
	// A missing folder has none and no error.
	Copies []RepositoryCopy `json:"copies"`
	// FolderReadError says why the folder itself could not be listed.
	FolderReadError string `json:"folder_read_error,omitempty"`
}

// MachineRepositoryCopies is one machine's latest report, as
// GET /machines/repository-copies answers it.
type MachineRepositoryCopies struct {
	MachineID   string    `json:"machine_id"`
	MachineName string    `json:"machine_name"`
	Transport   Transport `json:"transport"`
	// Connected says whether the machine's runner is connected now. It is
	// always true for this server's own machine, which needs no runner.
	Connected          bool             `json:"connected"`
	RepositoriesFolder string           `json:"repositories_folder"`
	ReadAt             time.Time        `json:"read_at"`
	Copies             []RepositoryCopy `json:"copies"`
	FolderReadError    string           `json:"folder_read_error,omitempty"`
}
