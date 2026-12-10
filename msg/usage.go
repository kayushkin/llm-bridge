package msg

import "encoding/json"

// TokenUsage tracks token consumption across all providers.
type TokenUsage struct {
	InputTokens      int `json:"input_tokens"`
	OutputTokens     int `json:"output_tokens"`
	TotalTokens      int `json:"total_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int `json:"cache_write_tokens,omitempty"`
	ReasoningTokens  int `json:"reasoning_tokens,omitempty"`
	ContextTokens    int `json:"context_tokens,omitempty"`
	ContextLimit     int `json:"context_limit,omitempty"`

	// AutoCompactThresholdTokens is the context size, in tokens, at which the
	// harness compacts the conversation by itself. Like ContextTokens and
	// ContextLimit it is state, not consumption: the newest value wins and it
	// is never summed. Zero (and so absent on the wire) means the harness did
	// not report one, or its auto-compact is off.
	AutoCompactThresholdTokens int `json:"auto_compact_threshold_tokens,omitempty"`

	Overflow map[string]json.RawMessage `json:"_overflow,omitempty"`
}

// Cost tracks monetary cost of a request.
type Cost struct {
	TotalUSD     float64 `json:"total_usd"`
	InputUSD     float64 `json:"input_usd,omitempty"`
	OutputUSD    float64 `json:"output_usd,omitempty"`
	IsByok       bool    `json:"is_byok,omitempty"`
	UpstreamCost float64 `json:"upstream_cost,omitempty"`
	// ACU is what the harness reports the work cost in Cognition's ACUs
	// (Devin's billing unit), as reported, never converted. A harness that
	// bills in ACUs leaves TotalUSD at zero; turning ACUs into dollars needs
	// the operator's price per ACU and is the reader's job.
	ACU float64 `json:"acu,omitempty"`
}
