package cmd

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/shibataka000/agents-notify/notification"
)

func TestRootCommand(t *testing.T) {
	const stop = `{"hook_event_name":"Stop"}`
	tests := []struct {
		name    string
		args    []string
		stdin   string
		sendErr error
		wantApp string
		wantErr bool
	}{
		{name: "claude", args: []string{"claude"}, stdin: stop, wantApp: "Claude Code"},
		{name: "copilot", args: []string{"copilot"}, stdin: stop, wantApp: "GitHub Copilot CLI"},
		{name: "codex notify", args: []string{"codex", `{"type":"agent-turn-complete"}`}, wantApp: "Codex"},
		{name: "codex hook", args: []string{"codex"}, stdin: `{"hook_event_name":"PermissionRequest"}`, wantApp: "Codex"},
		{name: "send failure", args: []string{"claude"}, stdin: stop, sendErr: errors.New("failed"), wantApp: "Claude Code", wantErr: true},
		{name: "invalid payload", args: []string{"claude"}, stdin: "x", wantErr: true},
		{name: "too many arguments", args: []string{"codex", "a", "b"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var app string
			root := NewRootCommand(func(n notification.Notification) error {
				app = n.AppName
				return tt.sendErr
			})
			var stdout bytes.Buffer
			root.SetArgs(tt.args)
			root.SetIn(strings.NewReader(tt.stdin))
			root.SetOut(&stdout)
			root.SetErr(io.Discard)

			if err := root.Execute(); (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if app != tt.wantApp {
				t.Errorf("app name = %q, want %q", app, tt.wantApp)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
		})
	}
}
