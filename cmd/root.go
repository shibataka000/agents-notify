// Package cmd defines the command line interface of agents-notify.
package cmd

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/shibataka000/agents-notify/notification"
)

// SendFunc sends a desktop notification.
type SendFunc func(notification.Notification) error

// NewRootCommand returns the root command which sends notifications with send.
func NewRootCommand(send SendFunc) *cobra.Command {
	root := &cobra.Command{
		Use:          "agents-notify",
		Short:        "Notify the user when a coding agent is waiting for input",
		SilenceUsage: true,
	}
	root.AddCommand(
		newClaudeCommand(send),
		newCodexCommand(send),
		newCopilotCommand(send),
	)
	return root
}

// notify reads the payload from r, parses it and sends the notification.
func notify(r io.Reader, parse func([]byte) (notification.Notification, error), send SendFunc) error {
	payload, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	n, err := parse(payload)
	if err != nil {
		return err
	}
	return send(n)
}
