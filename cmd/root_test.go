package cmd

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRootCommand(t *testing.T) {
	const stop = `{"hook_event_name":"Stop","last_assistant_message":"done"}`
	type notification struct{ appName, title, message string }
	tests := []struct {
		name    string
		args    []string
		stdin   string
		sendErr error
		want    notification
		wantErr bool
	}{
		{name: "claude", args: []string{"claude"}, stdin: stop, want: notification{"Claude Code", "Stop", "done"}},
		{name: "codex", args: []string{"codex"}, stdin: stop, want: notification{"Codex", "Stop", "done"}},
		{name: "copilot", args: []string{"copilot"}, stdin: stop, want: notification{"GitHub Copilot CLI", "Stop", ""}},
		{name: "send failure", args: []string{"claude"}, stdin: stop, sendErr: errors.New("failed"), want: notification{"Claude Code", "Stop", "done"}, wantErr: true},
		{name: "invalid payload", args: []string{"claude"}, stdin: "x", wantErr: true},
		{name: "empty payload", args: []string{"codex"}, wantErr: true},
		{name: "codex argument", args: []string{"codex", stop}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got notification
			root := NewRootCommand(func(appName, title, message string) error {
				got = notification{appName, title, message}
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
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
		})
	}
}
