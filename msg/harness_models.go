package msg

import (
	"slices"
	"time"
)

// What a harness's own program says it can run.
//
// The model registry says which models exist and what they cost. It cannot say
// which of them a harness's installed program offers on the login it uses, in
// what order, or which efforts each one takes: those change with the program's
// release and the account's plan, and only the program knows. So a wrapper
// that can ask its program answers `-models` with a HarnessModelList, the
// server keeps the last answer for each harness, and every picker of a model
// or an effort reads that. A HarnessModel's ID is joined to the registry for
// its cost.

// EffortPersistent is the effort level a program publishes for persistent
// mode, in which the model works on for hours, resting between checks, until
// the task is done or someone stops it. It is a mode more than a level: it
// fixes the effort, and it is a poor default for anything short. So a
// HarnessModel reports it as SupportsPersistent and leaves it out of Efforts,
// and a session turns it on with its own setting (ConfigSessionRequest's
// Persistent) that keeps the effort chosen beside it.
const EffortPersistent = "persistent"

// HarnessModelEffort is one effort level a model takes.
type HarnessModelEffort struct {
	// Value is the word the program takes: "low", "xhigh", "ultra".
	Value string `json:"value"`
	// Description is the program's own sentence about it, when it has one.
	Description string `json:"description,omitempty"`
}

// HarnessModelServiceTier is one speed a model can be run at beside its
// standard one, which every model has and no list names: a session at standard
// speed has no service tier.
type HarnessModelServiceTier struct {
	// ID is the word the program takes: "priority" for Codex, "fast" for
	// Claude Code.
	ID string `json:"id"`
	// Name is the program's name for it: "Fast".
	Name string `json:"name"`
	// Description says what it gains and costs, in the program's words when
	// it has any.
	Description string `json:"description,omitempty"`
	// OutsidePlan says the login's subscription does not cover the tier: every
	// call at it is paid for in credits on top of the plan. False when the
	// plan covers it, however much faster it uses the allowance up, and when
	// the login pays by the token anyway.
	OutsidePlan bool `json:"outside_plan"`
}

// HarnessModel is one model a harness's program offers.
type HarnessModel struct {
	ID ModelID `json:"id"`
	// Name is the program's name for it: "GPT-6.3-Astra", "Opus 5.6".
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Efforts are the levels the model takes, lowest first, without
	// EffortPersistent. Empty means the model has no effort setting.
	Efforts []HarnessModelEffort `json:"efforts"`
	// DefaultEffort is the level the program uses when none is set. Empty
	// when the program does not say.
	DefaultEffort string `json:"default_effort,omitempty"`
	// SupportsPersistent says the model can be put in persistent mode.
	SupportsPersistent bool `json:"supports_persistent"`
	// ServiceTiers are the speeds the model can be run at beside standard.
	// Empty means standard is the only one.
	ServiceTiers []HarnessModelServiceTier `json:"service_tiers"`
	// ContextWindow is in tokens; 0 when the program does not say.
	ContextWindow int `json:"context_window,omitempty"`
}

// TakesEffort reports whether effort is one of the model's levels.
func (model HarnessModel) TakesEffort(effort string) bool {
	return slices.ContainsFunc(model.Efforts, func(level HarnessModelEffort) bool { return level.Value == effort })
}

// ServiceTier answers the model's service tier with the id, and whether it has
// one.
func (model HarnessModel) ServiceTier(id string) (HarnessModelServiceTier, bool) {
	index := slices.IndexFunc(model.ServiceTiers, func(tier HarnessModelServiceTier) bool { return tier.ID == id })
	if index < 0 {
		return HarnessModelServiceTier{}, false
	}
	return model.ServiceTiers[index], true
}

// HarnessModelList is every model a harness's program offers, in the
// program's own order.
type HarnessModelList struct {
	Harness Harness `json:"harness"`
	// ProgramVersion is the release of the program that answered.
	ProgramVersion string         `json:"program_version"`
	Models         []HarnessModel `json:"models"`
	// ReadAt is when the server last read the list; nil from the wrapper.
	ReadAt *time.Time `json:"read_at,omitempty"`
}

// Model answers the model with the id, and whether the program offers it.
func (list HarnessModelList) Model(id ModelID) (HarnessModel, bool) {
	index := slices.IndexFunc(list.Models, func(model HarnessModel) bool { return model.ID == id })
	if index < 0 {
		return HarnessModel{}, false
	}
	return list.Models[index], true
}
