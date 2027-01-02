package claude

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
		{"Elicitation", `{"hook_event_name":"Elicitation","message":"v"}`, "Elicitation", "v"},
		{"Stop", `{"hook_event_name":"Stop","last_assistant_message":"v"}`, "Stop", "v"},
		{"SubagentStop", `{"hook_event_name":"SubagentStop","last_assistant_message":"v"}`, "SubagentStop", "v"},
		{"StopFailure", `{"hook_event_name":"StopFailure","last_assistant_message":"v"}`, "StopFailure", "v"},
		{"StopFailure error", `{"hook_event_name":"StopFailure","error":"rate_limit"}`, "StopFailure", "rate_limit"},
		{"PreToolUse description", `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PreToolUse", "list"},
		{"PreToolUse command", `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PreToolUse", "ls"},
		{"PreToolUse tool name", `{"hook_event_name":"PreToolUse","tool_name":"mcp__a__b","tool_input":["x"]}`, "PreToolUse", "mcp__a__b"},
		{"PostToolUse description", `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PostToolUse", "list"},
		{"PostToolUse command", `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PostToolUse", "ls"},
		{"PostToolUse tool name", `{"hook_event_name":"PostToolUse","tool_name":"mcp__a__b","tool_input":["x"]}`, "PostToolUse", "mcp__a__b"},
		{"PermissionRequest description", `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PermissionRequest", "list"},
		{"PermissionRequest command", `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PermissionRequest", "ls"},
		{"PermissionRequest tool name", `{"hook_event_name":"PermissionRequest","tool_name":"mcp__a__b","tool_input":["x"]}`, "PermissionRequest", "mcp__a__b"},
		{"PreSkillShellCommand description", `{"hook_event_name":"PreSkillShellCommand","tool_name":"Bash","tool_input":{"command":"ls","description":"list"}}`, "PreSkillShellCommand", "list"},
		{"PreSkillShellCommand command", `{"hook_event_name":"PreSkillShellCommand","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`, "PreSkillShellCommand", "ls"},
		{"PreSkillShellCommand tool name", `{"hook_event_name":"PreSkillShellCommand","tool_name":"mcp__a__b","tool_input":["x"]}`, "PreSkillShellCommand", "mcp__a__b"},
		{"PostToolUseFailure", `{"hook_event_name":"PostToolUseFailure","error":"v"}`, "PostToolUseFailure", "v"},
		{"PermissionDenied", `{"hook_event_name":"PermissionDenied","reason":"v"}`, "PermissionDenied", "v"},
		{"SessionEnd", `{"hook_event_name":"SessionEnd","reason":"v"}`, "SessionEnd", "v"},
		{"Interrupt", `{"hook_event_name":"Interrupt","reason":"v"}`, "Interrupt", "v"},
		{"UserPromptSubmit", `{"hook_event_name":"UserPromptSubmit","prompt":"v"}`, "UserPromptSubmit", "v"},
		{"UserPromptExpansion", `{"hook_event_name":"UserPromptExpansion","prompt":"v"}`, "UserPromptExpansion", "v"},
		{"SessionStart", `{"hook_event_name":"SessionStart","source":"v"}`, "SessionStart", "v"},
		{"SubagentStart", `{"hook_event_name":"SubagentStart","agent_type":"v"}`, "SubagentStart", "v"},
		{"PreCompact", `{"hook_event_name":"PreCompact","custom_instructions":"v"}`, "PreCompact", "v"},
		{"PostCompact", `{"hook_event_name":"PostCompact","compact_summary":"v"}`, "PostCompact", "v"},
		{"Setup", `{"hook_event_name":"Setup","trigger":"v"}`, "Setup", "v"},
		{"InstructionsLoaded", `{"hook_event_name":"InstructionsLoaded","file_path":"v"}`, "InstructionsLoaded", "v"},
		{"ConfigChange", `{"hook_event_name":"ConfigChange","file_path":"v"}`, "ConfigChange", "v"},
		{"FileChanged", `{"hook_event_name":"FileChanged","file_path":"v"}`, "FileChanged", "v"},
		{"MessageDisplay", `{"hook_event_name":"MessageDisplay","delta":"v"}`, "MessageDisplay", "v"},
		{"TaskCreated", `{"hook_event_name":"TaskCreated","task_subject":"v"}`, "TaskCreated", "v"},
		{"TaskCompleted", `{"hook_event_name":"TaskCompleted","task_subject":"v"}`, "TaskCompleted", "v"},
		{"TeammateIdle", `{"hook_event_name":"TeammateIdle","teammate_name":"v"}`, "TeammateIdle", "v"},
		{"CwdChanged", `{"hook_event_name":"CwdChanged","new_cwd":"v"}`, "CwdChanged", "v"},
		{"DirectoryAdded", `{"hook_event_name":"DirectoryAdded","directory":"v"}`, "DirectoryAdded", "v"},
		{"WorktreeCreate", `{"hook_event_name":"WorktreeCreate","name":"v"}`, "WorktreeCreate", "v"},
		{"WorktreeRemove", `{"hook_event_name":"WorktreeRemove","worktree_path":"v"}`, "WorktreeRemove", "v"},
		{"PreModelSwitch", `{"hook_event_name":"PreModelSwitch","to_model":"v"}`, "PreModelSwitch", "v"},
		{"PostModelSwitch", `{"hook_event_name":"PostModelSwitch","to_model":"v"}`, "PostModelSwitch", "v"},
		{"ElicitationResult", `{"hook_event_name":"ElicitationResult","action":"v"}`, "ElicitationResult", "v"},
		{"PostToolBatch empty", `{"hook_event_name":"PostToolBatch","tool_calls":[]}`, "PostToolBatch", ""},
		{"PreCompact empty", `{"hook_event_name":"PreCompact","custom_instructions":null}`, "PreCompact", ""},
		{"Unknown empty", `{"hook_event_name":"Unknown","message":"m"}`, "Unknown", ""},
		{"value is not modified", `{"hook_event_name":"Stop","last_assistant_message":"- <b> & $x\n\n  あああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああああ"}`, "Stop", "- <b> & $x\n\n  " + strings.Repeat("あ", 201)},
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
