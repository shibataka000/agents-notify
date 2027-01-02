// Package copilot handles the input payloads of GitHub Copilot CLI hooks.
//
// The hooks must be configured with PascalCase event names, otherwise the
// payloads have no event name.
package copilot

import (
	"cmp"
	"encoding/json"
)

// InputPayload is the input of a GitHub Copilot CLI hook.
// Only the fields used for notifications are declared.
type InputPayload struct {
	HookEventName string `json:"hook_event_name"`

	AgentName          string `json:"agent_name"`
	CustomInstructions string `json:"custom_instructions"`
	// Error is a string or an object depending on the event.
	Error                json.RawMessage `json:"error"`
	LastAssistantMessage string          `json:"last_assistant_message"`
	Message              string          `json:"message"`
	Prompt               string          `json:"prompt"`
	Reason               string          `json:"reason"`
	Source               string          `json:"source"`
	ToolName             string          `json:"tool_name"`
	// ToolInput depends on the tool and is not always an object.
	ToolInput json.RawMessage `json:"tool_input"`
}

// NotifyTitle returns the title of the notification.
func (p InputPayload) NotifyTitle() string {
	return p.HookEventName
}

// NotifyMessage returns the message of the notification.
// It is empty if the event has no suitable field.
func (p InputPayload) NotifyMessage() string {
	switch p.HookEventName {
	case "Notification":
		return p.Message
	case "SubagentStop":
		return p.LastAssistantMessage
	case "PreToolUse", "PostToolUse", "PermissionRequest":
		return p.toolDetail()
	case "PostToolUseFailure":
		return p.errorText()
	case "ErrorOccurred":
		return p.errorMessage()
	case "UserPromptSubmit":
		return p.Prompt
	case "SessionStart":
		return p.Source
	case "SessionEnd":
		return p.Reason
	case "SubagentStart":
		return p.AgentName
	case "PreCompact":
		return p.CustomInstructions
	}
	return ""
}

// errorText returns the error which is a string.
func (p InputPayload) errorText() string {
	var s string
	// The message is empty if the error is missing or has another type.
	_ = json.Unmarshal(p.Error, &s)
	return s
}

// errorMessage returns the message of the error which is an object.
func (p InputPayload) errorMessage() string {
	var e struct {
		Message string `json:"message"`
	}
	// The message is empty if the error is missing or has another type.
	_ = json.Unmarshal(p.Error, &e)
	return e.Message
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
