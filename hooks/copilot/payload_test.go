package copilot

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInputPayload(t *testing.T) {
	tests := []struct {
		name        string
		payload     string
		wantTitle   string
		wantMessage string
	}{
		{"Notification", `{"hook_event_name":"Notification","message":"v"}`, "Notification", "v"},
		{"SubagentStop", `{"hook_event_name":"SubagentStop","last_assistant_message":"v"}`, "SubagentStop", "v"},
		{"PreToolUse description", `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PreToolUse", "list"},
		{"PreToolUse command", `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PreToolUse", "ls"},
		{"PreToolUse tool name", `{"hook_event_name":"PreToolUse","tool_name":"mcp__a__b","tool_input":["x"]}`, "PreToolUse", "mcp__a__b"},
		{"PostToolUse description", `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PostToolUse", "list"},
		{"PostToolUse command", `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PostToolUse", "ls"},
		{"PostToolUse tool name", `{"hook_event_name":"PostToolUse","tool_name":"mcp__a__b","tool_input":["x"]}`, "PostToolUse", "mcp__a__b"},
		{"PermissionRequest description", `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PermissionRequest", "list"},
		{"PermissionRequest command", `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PermissionRequest", "ls"},
		{"PermissionRequest tool name", `{"hook_event_name":"PermissionRequest","tool_name":"mcp__a__b","tool_input":["x"]}`, "PermissionRequest", "mcp__a__b"},
		{"PostToolUseFailure", `{"hook_event_name":"PostToolUseFailure","error":"v"}`, "PostToolUseFailure", "v"},
		{"UserPromptSubmit", `{"hook_event_name":"UserPromptSubmit","prompt":"v"}`, "UserPromptSubmit", "v"},
		{"SessionStart", `{"hook_event_name":"SessionStart","source":"v"}`, "SessionStart", "v"},
		{"SessionEnd", `{"hook_event_name":"SessionEnd","reason":"v"}`, "SessionEnd", "v"},
		{"SubagentStart", `{"hook_event_name":"SubagentStart","agent_name":"v"}`, "SubagentStart", "v"},
		{"PreCompact", `{"hook_event_name":"PreCompact","custom_instructions":"v"}`, "PreCompact", "v"},
		{"ErrorOccurred", `{"hook_event_name":"ErrorOccurred","error":{"message":"boom","name":"Error"}}`, "ErrorOccurred", "boom"},
		{"ErrorOccurred empty", `{"hook_event_name":"ErrorOccurred"}`, "ErrorOccurred", ""},
		{"PostToolUseFailure empty", `{"hook_event_name":"PostToolUseFailure","error":{"message":"m"}}`, "PostToolUseFailure", ""},
		{"Stop empty", `{"hook_event_name":"Stop","stop_reason":"end_turn"}`, "Stop", ""},
		{"Unknown empty", `{"hook_event_name":"Unknown","timestamp":1}`, "Unknown", ""},
		{"value is not modified", `{"hook_event_name":"Notification","message":"- <b> & $x\n\n  あああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああ"}`, "Notification", "- <b> & $x\n\n  " + strings.Repeat("あ", 201)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p InputPayload
			if err := json.Unmarshal([]byte(tt.payload), &p); err != nil {
				t.Fatal(err)
			}
			if got := p.NotifyTitle(); got != tt.wantTitle {
				t.Errorf("title = %q, want %q", got, tt.wantTitle)
			}
			if got := p.NotifyMessage(); got != tt.wantMessage {
				t.Errorf("message = %q, want %q", got, tt.wantMessage)
			}
		})
	}
}
