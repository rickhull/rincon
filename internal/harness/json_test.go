package harness

import (
	"testing"
)

// Fixture: successful mistral-small-latest response from pi --mode json.
// The full JSONL stream includes session, agent_start, turn_start,
// user message events, many message_update streaming events, and the
// terminal turn_end + agent_end. Only turn_end and agent_end matter.
const piJSONLSuccess = `{"type":"session","version":3,"id":"019d-test"}
{"type":"agent_start"}
{"type":"turn_start"}
{"type":"message_start","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}
{"type":"message_end","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}
{"type":"message_start","message":{"role":"assistant","content":[{"type":"text","text":""}],"usage":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"totalTokens":0,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"total":0}},"stopReason":"stop"}}
{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"PONG"}}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"PONG"}],"api":"mistral-conversations","provider":"mistral","model":"mistral-small-latest","usage":{"input":378,"output":29,"cacheRead":0,"cacheWrite":0,"totalTokens":407,"cost":{"input":0.0000567,"output":0.0000174,"cacheRead":0,"cacheWrite":0,"total":0.0000741}},"stopReason":"stop"}}
{"type":"turn_end","message":{"role":"assistant","content":[{"type":"thinking","thinking":"The user wants PONG."},{"type":"text","text":"PONG"}],"usage":{"input":378,"output":29,"cacheRead":0,"cacheWrite":0,"totalTokens":407,"cost":{"input":0.0000567,"output":0.0000174,"cacheRead":0,"cacheWrite":0,"total":0.0000741}},"stopReason":"stop"},"toolResults":[]}
{"type":"agent_end","messages":[{"role":"user","content":[{"type":"text","text":"hello"}]},{"role":"assistant","content":[{"type":"text","text":"PONG"}],"usage":{"input":378,"output":29,"cacheRead":0,"cacheWrite":0,"totalTokens":407,"cost":{"input":0.0000567,"output":0.0000174,"cacheRead":0,"cacheWrite":0,"total":0.0000741}}}]}
`

func TestParsePiJSONLSuccess(t *testing.T) {
	r := parsePiJSONL(piJSONLSuccess)
	if r.Text != "PONG" {
		t.Errorf("Text = %q, want PONG", r.Text)
	}
	if r.Usage.TotalTokens != 407 {
		t.Errorf("TotalTokens = %d, want 407", r.Usage.TotalTokens)
	}
	if r.Usage.InputTokens != 378 {
		t.Errorf("InputTokens = %d, want 378", r.Usage.InputTokens)
	}
	if r.Usage.OutputTokens != 29 {
		t.Errorf("OutputTokens = %d, want 29", r.Usage.OutputTokens)
	}
	if r.Usage.CostTotal <= 0 {
		t.Errorf("CostTotal = %f, want > 0", r.Usage.CostTotal)
	}
}

// Fixture: error response (429 rate-limited). turn_end still exists but
// content is empty and usage is zeroed.
const piJSONLError = `{"type":"session","version":3,"id":"019d-err"}
{"type":"agent_start"}
{"type":"turn_start"}
{"type":"message_start","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}
{"type":"message_end","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}
{"type":"message_start","message":{"role":"assistant","content":[],"usage":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"totalTokens":0,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"total":0}},"stopReason":"error","errorMessage":"429 rate limited"}}
{"type":"message_end","message":{"role":"assistant","content":[],"usage":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"totalTokens":0,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"total":0}},"stopReason":"error","errorMessage":"429 rate limited"}}
{"type":"turn_end","message":{"role":"assistant","content":[],"usage":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"totalTokens":0,"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"total":0}},"stopReason":"error","errorMessage":"429 rate limited"},"toolResults":[]}
{"type":"agent_end","messages":[]}
`

func TestParsePiJSONLError(t *testing.T) {
	r := parsePiJSONL(piJSONLError)
	if r.Text != "" {
		t.Errorf("Text = %q, want empty", r.Text)
	}
	if r.StopReason != "error" {
		t.Errorf("StopReason = %q, want error", r.StopReason)
	}
	if r.ErrorMessage != "429 rate limited" {
		t.Errorf("ErrorMessage = %q, want 429 rate limited", r.ErrorMessage)
	}
	if r.Usage.TotalTokens != 0 {
		t.Errorf("TotalTokens = %d, want 0 on error", r.Usage.TotalTokens)
	}
}

func TestParsePiJSONLEmpty(t *testing.T) {
	r := parsePiJSONL("")
	if r.Text != "" {
		t.Errorf("Text = %q, want empty", r.Text)
	}
	if r.Usage.TotalTokens != 0 {
		t.Errorf("TotalTokens = %d, want 0", r.Usage.TotalTokens)
	}
}

func TestParsePiJSONLMultipleTextBlocks(t *testing.T) {
	input := `{"type":"turn_end","message":{"role":"assistant","content":[{"type":"text","text":"first"},{"type":"thinking","thinking":"inner"},{"type":"text","text":"second"}],"usage":{"input":100,"output":50,"totalTokens":150,"cost":{"input":0.001,"output":0.002,"total":0.003}}},"toolResults":[]}
`
	r := parsePiJSONL(input)
	if r.Text != "firstsecond" {
		t.Errorf("Text = %q, want firstsecond", r.Text)
	}
	if r.Usage.TotalTokens != 150 {
		t.Errorf("TotalTokens = %d, want 150", r.Usage.TotalTokens)
	}
}
