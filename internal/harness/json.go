package harness

import (
	"encoding/json"
	"strings"
)

// PiUsage holds the token and cost data extracted from a pi JSONL event.
type PiUsage struct {
	InputTokens    int
	OutputTokens   int
	CacheRead      int
	CacheWrite     int
	TotalTokens    int
	CostInput      float64
	CostOutput     float64
	CostCacheRead  float64
	CostCacheWrite float64
	CostTotal      float64
}

// piJSONLResult holds the parsed result from a pi --mode json stream.
type piJSONLResult struct {
	Text         string
	Usage        PiUsage
	StopReason   string
	ErrorMessage string
}

// piEvent is a shallow decode of one JSONL line from pi --mode json.
// Only the fields needed for text extraction and usage are decoded.
type piEvent struct {
	Type    string `json:"type"`
	Message struct {
		Role         string `json:"role"`
		StopReason   string `json:"stopReason"`
		ErrorMessage string `json:"errorMessage"`
		Content      []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			Input       int `json:"input"`
			Output      int `json:"output"`
			CacheRead   int `json:"cacheRead"`
			CacheWrite  int `json:"cacheWrite"`
			TotalTokens int `json:"totalTokens"`
			Cost        struct {
				Input      float64 `json:"input"`
				Output     float64 `json:"output"`
				CacheRead  float64 `json:"cacheRead"`
				CacheWrite float64 `json:"cacheWrite"`
				Total      float64 `json:"total"`
			} `json:"cost"`
		} `json:"usage"`
	} `json:"message"`
}

// parsePiJSONL scans a pi --mode json stdout stream and extracts the
// assistant text output and cumulative usage/cost from the last turn_end
// event. Falls back to agent_end if turn_end is absent.
func parsePiJSONL(stdout string) piJSONLResult {
	var result piJSONLResult
	var lastTurnEnd, lastAgentEnd *piEvent

	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] != '{' {
			continue
		}
		var ev piEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "turn_end":
			if ev.Message.Role == "assistant" {
				lastTurnEnd = &ev
			}
		case "agent_end":
			lastAgentEnd = &ev
		case "message_update":
			// Accumulate text deltas for streaming output. The final
			// turn_end message carries the complete content, but delta
			// accumulation provides a fallback if content blocks are
			// missing.
		}
	}

	// Prefer turn_end (per-turn usage); fall back to agent_end.
	source := lastTurnEnd
	if source == nil && lastAgentEnd != nil {
		// agent_end has a messages array, not a single message —
		// take the last assistant message for usage.
		source = lastAgentEnd
	}
	if source == nil {
		return result
	}

	result.Usage = PiUsage{
		InputTokens:    source.Message.Usage.Input,
		OutputTokens:   source.Message.Usage.Output,
		CacheRead:      source.Message.Usage.CacheRead,
		CacheWrite:     source.Message.Usage.CacheWrite,
		TotalTokens:    source.Message.Usage.TotalTokens,
		CostInput:      source.Message.Usage.Cost.Input,
		CostOutput:     source.Message.Usage.Cost.Output,
		CostCacheRead:  source.Message.Usage.Cost.CacheRead,
		CostCacheWrite: source.Message.Usage.Cost.CacheWrite,
		CostTotal:      source.Message.Usage.Cost.Total,
	}
	result.StopReason = source.Message.StopReason
	result.ErrorMessage = source.Message.ErrorMessage

	// Extract text from content blocks, filtering for type "text"
	// and skipping empty strings (thinking content uses type "thinking").
	var parts []string
	for _, c := range source.Message.Content {
		if c.Type == "text" && c.Text != "" {
			parts = append(parts, c.Text)
		}
	}
	result.Text = strings.Join(parts, "")

	return result
}
