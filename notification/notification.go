// Package notification builds desktop notifications from coding agent events.
package notification

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gen2brain/beeep"
)

const (
	claudeAppName  = "Claude Code"
	codexAppName   = "Codex"
	copilotAppName = "GitHub Copilot CLI"

	completedTitle  = "応答が完了しました"
	attentionTitle  = "確認してください"
	permissionTitle = "承認が必要です"

	waitingBody    = "入力を待っています"
	permissionBody = "ツールの実行許可を待っています"

	// maxBodyLength is the maximum number of characters in a notification body.
	maxBodyLength = 200
)

// Notification is a desktop notification.
type Notification struct {
	AppName string
	Title   string
	Body    string
}

// Send shows n on the desktop.
func Send(n Notification) error {
	beeep.AppName = n.AppName
	return beeep.Notify(n.Title, n.Body, "")
}

// hookPayload is the input of the hooks. Only the fields used for notifications are declared.
type hookPayload struct {
	HookEventName        string `json:"hook_event_name"`
	Title                string `json:"title"`
	Message              string `json:"message"`
	LastAssistantMessage string `json:"last_assistant_message"`
	ToolName             string `json:"tool_name"`
	// ToolInput depends on the tool and is not always an object.
	ToolInput json.RawMessage `json:"tool_input"`
}

// ParseClaude parses the payload of a Claude Code hook.
func ParseClaude(payload []byte) (Notification, error) {
	return parseHook(claudeAppName, payload, "Notification", "Stop")
}

// ParseCopilot parses the payload of a GitHub Copilot CLI hook.
// The hook must be configured with a PascalCase event name, otherwise the payload has no event name.
func ParseCopilot(payload []byte) (Notification, error) {
	return parseHook(copilotAppName, payload, "Notification", "Stop")
}

// ParseCodexHook parses the payload of a Codex hook.
func ParseCodexHook(payload []byte) (Notification, error) {
	return parseHook(codexAppName, payload, "PermissionRequest")
}

// ParseCodexNotify parses the payload passed to the Codex notify program.
func ParseCodexNotify(payload []byte) (Notification, error) {
	var p struct {
		Type                 string `json:"type"`
		LastAssistantMessage string `json:"last-assistant-message"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return Notification{}, fmt.Errorf("parse payload: %w", err)
	}
	if p.Type != "agent-turn-complete" {
		return Notification{}, fmt.Errorf("unsupported notification type: %q", p.Type)
	}
	return newNotification(codexAppName, completedTitle, p.LastAssistantMessage, waitingBody), nil
}

// parseHook parses a hook payload whose event is one of events.
func parseHook(appName string, payload []byte, events ...string) (Notification, error) {
	var p hookPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return Notification{}, fmt.Errorf("parse payload: %w", err)
	}
	for _, event := range events {
		if p.HookEventName != event {
			continue
		}
		switch event {
		case "Notification":
			return newNotification(appName, cmp.Or(p.Title, attentionTitle), p.Message, waitingBody), nil
		case "Stop":
			return newNotification(appName, completedTitle, p.LastAssistantMessage, waitingBody), nil
		case "PermissionRequest":
			return newNotification(appName, permissionTitle, describeTool(p.ToolName, p.ToolInput), permissionBody), nil
		}
	}
	return Notification{}, fmt.Errorf("unsupported hook event: %q", p.HookEventName)
}

// describeTool describes the tool call which requires permission.
func describeTool(name string, input json.RawMessage) string {
	var in struct {
		Description string `json:"description"`
		Command     string `json:"command"`
	}
	// The detail is optional, so inputs of other shapes are ignored.
	if err := json.Unmarshal(input, &in); err != nil {
		return name
	}
	detail := cmp.Or(in.Description, in.Command)
	if name == "" || detail == "" {
		return cmp.Or(name, detail)
	}
	return name + ": " + detail
}

// newNotification returns a notification whose body is a single line of limited length.
func newNotification(appName, title, body, fallback string) Notification {
	body = cmp.Or(strings.Join(strings.Fields(body), " "), fallback)
	if r := []rune(body); len(r) > maxBodyLength {
		body = string(r[:maxBodyLength-1]) + "…"
	}
	return Notification{AppName: appName, Title: title, Body: body}
}
