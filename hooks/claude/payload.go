// Package claude handles the input payloads of Claude Code hooks.
package claude

import (
	"cmp"
	"encoding/json"
)

// InputPayload is the input of a Claude Code hook.
// Only the fields used for notifications are declared.
type InputPayload struct {
	HookEventName string `json:"hook_event_name"`

	Action               string `json:"action"`
	AgentType            string `json:"agent_type"`
	CompactSummary       string `json:"compact_summary"`
	CustomInstructions   string `json:"custom_instructions"`
	Delta                string `json:"delta"`
	Directory            string `json:"directory"`
	Error                string `json:"error"`
	FilePath             string `json:"file_path"`
	LastAssistantMessage string `json:"last_assistant_message"`
	Message              string `json:"message"`
	Name                 string `json:"name"`
	NewCwd               string `json:"new_cwd"`
	Prompt               string `json:"prompt"`
	Reason               string `json:"reason"`
	Source               string `json:"source"`
	TaskSubject          string `json:"task_subject"`
	TeammateName         string `json:"teammate_name"`
	ToModel              string `json:"to_model"`
	ToolName             string `json:"tool_name"`
	// ToolInput depends on the tool and is not always an object.
	ToolInput    json.RawMessage `json:"tool_input"`
	Trigger      string          `json:"trigger"`
	WorktreePath string          `json:"worktree_path"`
}

// NotifyTitle returns the title of the notification.
func (p InputPayload) NotifyTitle() string {
	return p.HookEventName
}

// NotifyMessage returns the message of the notification.
// It is empty if the event has no suitable field.
func (p InputPayload) NotifyMessage() string {
	switch p.HookEventName {
	case "Notification", "Elicitation":
		return p.Message
	case "Stop", "SubagentStop":
		return p.LastAssistantMessage
	case "StopFailure":
		return cmp.Or(p.LastAssistantMessage, p.Error)
	case "PreToolUse", "PostToolUse", "PermissionRequest", "PreSkillShellCommand":
		return p.toolDetail()
	case "PostToolUseFailure":
		return p.Error
	case "PermissionDenied", "SessionEnd", "Interrupt":
		return p.Reason
	case "UserPromptSubmit", "UserPromptExpansion":
		return p.Prompt
	case "SessionStart":
		return p.Source
	case "SubagentStart":
		return p.AgentType
	case "PreCompact":
		return p.CustomInstructions
	case "PostCompact":
		return p.CompactSummary
	case "Setup":
		return p.Trigger
	case "InstructionsLoaded", "ConfigChange", "FileChanged":
		return p.FilePath
	case "MessageDisplay":
		return p.Delta
	case "TaskCreated", "TaskCompleted":
		return p.TaskSubject
	case "TeammateIdle":
		return p.TeammateName
	case "CwdChanged":
		return p.NewCwd
	case "DirectoryAdded":
		return p.Directory
	case "WorktreeCreate":
		return p.Name
	case "WorktreeRemove":
		return p.WorktreePath
	case "PreModelSwitch", "PostModelSwitch":
		return p.ToModel
	case "ElicitationResult":
		return p.Action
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
