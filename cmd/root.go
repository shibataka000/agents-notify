// Package cmd defines the command line interface of agent-notify.
package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// NotifyFunc sends a desktop notification on behalf of appName.
type NotifyFunc func(appName, title, message string) error

// inputPayload is the input of a hook of a coding agent.
type inputPayload interface {
	NotifyTitle() string
	NotifyMessage() string
}

// NewRootCommand returns the root command which sends notifications with notify.
func NewRootCommand(notify NotifyFunc) *cobra.Command {
	root := &cobra.Command{
		Use:          "agent-notify",
		Short:        "Send desktop notifications for the hooks of coding agents",
		SilenceUsage: true,
	}
	root.AddCommand(
		newClaudeCommand(notify),
		newCodexCommand(notify),
		newCopilotCommand(notify),
	)
	return root
}

// handleHook reads the payload of type T from r and sends the notification.
func handleHook[T inputPayload](r io.Reader, appName string, notify NotifyFunc) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	var p T
	if err := json.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("parse payload: %w", err)
	}
	return notify(appName, p.NotifyTitle(), p.NotifyMessage())
}
