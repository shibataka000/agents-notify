// Package codex handles the input payloads of Codex hooks.
package codex

import (
	"cmp"
	"encoding/json"
)

// InputPayload is the input of a Codex hook.
// Only the fields used for notifications are declared.
type InputPayload struct {
	HookEventName string `json:"hook_event_name"`

	AgentType            string `json:"agent_type"`
	Error                string `json:"error"`
	LastAssistantMessage string `json:"last_assistant_message"`
	Prompt               string `json:"prompt"`
	Reason               string `json:"reason"`
	Source               string `json:"source"`
	ToolName             string `json:"tool_name"`
	// ToolInput depends on the tool and is not always an object.
	ToolInput json.RawMessage `json:"tool_input"`
	Trigger   string          `json:"trigger"`
}

// NotifyTitle returns the title of the notification.
func (p InputPayload) NotifyTitle() string {
	return p.HookEventName
}

// NotifyMessage returns the message of the notification.
// It is empty if the event has no suitable field.
func (p InputPayload) NotifyMessage() string {
	switch p.HookEventName {
	case "Stop", "SubagentStop":
		return p.LastAssistantMessage
	case "PreToolUse", "PostToolUse", "PermissionRequest":
		return p.toolDetail()
	case "UserPromptSubmit":
		return p.Prompt
	case "SessionStart":
		return p.Source
	case "SessionEnd":
		return p.Reason
	case "SubagentStart":
		return p.AgentType
	case "PreCompact", "PostCompact":
		return p.Trigger
	case "PostModelRequest":
		return p.Error
	}
	return ""
}

// toolDetail returns the description, the command or the name of the tool call.
func (p InputPayload) toolDetail() string {
	var in struct {
		Description string `json:"description"`
		Command     string `json:"command"`
	}
	// The detail is optional. Unmarshal fills the fields of the expected type even
	// if it returns an error for the others, so the error is ignored.
	_ = json.Unmarshal(p.ToolInput, &in)
	return cmp.Or(in.Description, in.Command, p.ToolName)
}
