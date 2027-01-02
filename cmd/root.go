// Package cmd defines the command line interface of agents-notify.
package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// SendFunc sends a desktop notification on behalf of appName.
type SendFunc func(appName, title, message string) error

// inputPayload is the input of a hook of a coding agent.
type inputPayload interface {
	NotifyTitle() string
	NotifyMessage() string
}

// NewRootCommand returns the root command which sends notifications with send.
func NewRootCommand(send SendFunc) *cobra.Command {
	root := &cobra.Command{
		Use:          "agents-notify",
		Short:        "Send desktop notifications for the hooks of coding agents",
		SilenceUsage: true,
	}
	root.AddCommand(
		newClaudeCommand(send),
		newCodexCommand(send),
		newCopilotCommand(send),
	)
	return root
}

// notify reads the payload of type T from r and sends the notification.
func notify[T inputPayload](r io.Reader, appName string, send SendFunc) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	var p T
	if err := json.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("parse payload: %w", err)
	}
	return send(appName, p.NotifyTitle(), p.NotifyMessage())
}
