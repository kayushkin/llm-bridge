package msg

import "encoding/json"

// OneShotRequest is a stateless, single-turn LLM call.
//
// It is not a session: there is no resumption, no event stream, no memory.
// The caller sends a prompt (with an optional JSON schema) and gets a single
// structured response back. Schema, when set, forces the model to emit JSON
// matching that schema — the bridge implementation hard-forces this via
// tool_choice if the underlying provider supports it.
type OneShotRequest struct {
	// Prompt is the user message. Required.
	Prompt string `json:"prompt"`

	// SystemPrompt is an optional system message.
	SystemPrompt string `json:"system_prompt,omitempty"`

	// Effort sets reasoning effort for this call. Empty leaves the CLI default.
	Effort string `json:"effort,omitempty"`

	// Model overrides the harness instance's default model. A request to the
	// server's POST /oneshot names ModelRole instead and leaves this empty.
	Model string `json:"model,omitempty"`

	// ModelRole names a model-store role ("balanced") for a request the server
	// routes itself (POST /oneshot): it tries the role's models in order,
	// each on the instance configured for that model's provider, until one
	// answers. Set this or Model, never both.
	ModelRole string `json:"model_role,omitempty"`

	// Caller names the feature making the call ("email-classifier"), so logs
	// and usage can say what the calls were for. Free text, for display only.
	Caller string `json:"caller,omitempty"`

	// Schema, when non-empty, is a JSON Schema (raw bytes) the response must
	// conform to. The bridge is expected to hard-force a tool call so that
	// the model returns valid JSON matching the schema.
	Schema json.RawMessage `json:"schema,omitempty"`

	// MaxTokens caps the model's response. 0 = harness default.
	MaxTokens int `json:"max_tokens,omitempty"`

	// Images are pictures sent with the prompt, ahead of it, for a model
	// that can see. A harness that cannot send them refuses the request
	// rather than answer without them, so a router tries the next model.
	Images []OneShotImage `json:"images,omitempty"`
}

// OneShotImage is one picture in a OneShotRequest.
type OneShotImage struct {
	// MediaType is image/jpeg, image/png, image/gif or image/webp.
	MediaType string `json:"media_type"`
	// DataBase64 is the image's bytes, base64.
	DataBase64 string `json:"data_base64"`
}

// OneShotResponse is the result of a OneShotRequest.
type OneShotResponse struct {
	// Text is the free-text response. Populated when no schema was requested,
	// or when the model emitted text alongside its tool call.
	Text string `json:"text,omitempty"`

	// Parsed is the schema-conformant JSON output. Populated only when the
	// request had a Schema and the model called the synthetic output tool.
	Parsed json.RawMessage `json:"parsed,omitempty"`

	// Usage tracks token consumption for cost accounting.
	Usage TokenUsage `json:"usage"`

	// Cost records what the harness reported. Operation budgets use list prices.
	Cost *Cost `json:"cost,omitempty"`

	// DurationMs is the wall-clock time of the call.
	DurationMs int64 `json:"duration_ms"`

	// StopReason is the underlying provider's stop reason (e.g. "end_turn",
	// "tool_use", "max_tokens"). Passed through unchanged.
	StopReason string `json:"stop_reason"`

	// Model is the resolved model identifier the provider used.
	Model string `json:"model,omitempty"`

	// InstanceID is the harness instance that answered. Set by the server's
	// POST /oneshot, which picks it.
	InstanceID string `json:"instance_id,omitempty"`

	// Attempts lists, in order, every model the server's POST /oneshot tried
	// or skipped before the one that answered, and why. Empty when the first
	// model answered.
	Attempts []OneShotAttempt `json:"attempts,omitempty"`
}

// OneShotAttempt is one model the server tried, or skipped, for a role.
type OneShotAttempt struct {
	Model      string `json:"model"`
	InstanceID string `json:"instance_id,omitempty"`
	// Skipped says why the model was not called ("anthropic seven_day limit at
	// 100%"); Error says why a call failed. Exactly one is set.
	Skipped string `json:"skipped,omitempty"`
	Error   string `json:"error,omitempty"`
}
