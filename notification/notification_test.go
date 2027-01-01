package notification

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		parse   func([]byte) (Notification, error)
		payload string
		want    Notification
		wantErr bool
	}{
		{
			name:    "claude notification",
			parse:   ParseClaude,
			payload: `{"hook_event_name":"Notification","message":"Claude needs your permission"}`,
			want:    Notification{claudeAppName, attentionTitle, "Claude needs your permission"},
		},
		{
			name:    "claude stop collapses whitespace",
			parse:   ParseClaude,
			payload: `{"hook_event_name":"Stop","last_assistant_message":"done.\n\n  next?"}`,
			want:    Notification{claudeAppName, completedTitle, "done. next?"},
		},
		{
			name:    "copilot notification with title",
			parse:   ParseCopilot,
			payload: `{"hook_event_name":"Notification","title":"Permission","message":"Run ls"}`,
			want:    Notification{copilotAppName, "Permission", "Run ls"},
		},
		{
			name:    "copilot stop without message",
			parse:   ParseCopilot,
			payload: `{"hook_event_name":"Stop","stop_reason":"end_turn"}`,
			want:    Notification{copilotAppName, completedTitle, waitingBody},
		},
		{
			name:    "codex notify",
			parse:   ParseCodexNotify,
			payload: `{"type":"agent-turn-complete","last-assistant-message":"fixed"}`,
			want:    Notification{codexAppName, completedTitle, "fixed"},
		},
		{
			name:    "codex permission request with description",
			parse:   ParseCodexHook,
			payload: `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"rm -rf x","description":"remove x"}}`,
			want:    Notification{codexAppName, permissionTitle, "Bash: remove x"},
		},
		{
			name:    "codex permission request with command",
			parse:   ParseCodexHook,
			payload: `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls","description":null}}`,
			want:    Notification{codexAppName, permissionTitle, "Bash: ls"},
		},
		{
			name:    "codex permission request with non-object input",
			parse:   ParseCodexHook,
			payload: `{"hook_event_name":"PermissionRequest","tool_name":"mcp__a__b","tool_input":["x"]}`,
			want:    Notification{codexAppName, permissionTitle, "mcp__a__b"},
		},
		{
			name:    "codex permission request without tool",
			parse:   ParseCodexHook,
			payload: `{"hook_event_name":"PermissionRequest"}`,
			want:    Notification{codexAppName, permissionTitle, permissionBody},
		},
		{
			name:    "long body is truncated by characters",
			parse:   ParseClaude,
			payload: `{"hook_event_name":"Stop","last_assistant_message":"` + strings.Repeat("あ", maxBodyLength+1) + `"}`,
			want:    Notification{claudeAppName, completedTitle, strings.Repeat("あ", maxBodyLength-1) + "…"},
		},
		{name: "unsupported event", parse: ParseClaude, payload: `{"hook_event_name":"PreToolUse"}`, wantErr: true},
		{name: "unsupported codex hook", parse: ParseCodexHook, payload: `{"hook_event_name":"Stop"}`, wantErr: true},
		{name: "unsupported codex type", parse: ParseCodexNotify, payload: `{"type":"other"}`, wantErr: true},
		{name: "invalid hook json", parse: ParseClaude, payload: `{`, wantErr: true},
		{name: "invalid notify json", parse: ParseCodexNotify, payload: ``, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.parse([]byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
