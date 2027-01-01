package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/shibataka000/agents-notify/notification"
)

func newCodexCommand(send SendFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "codex [payload]",
		Short: "Handle a Codex notify program call (argument) or PermissionRequest hook (stdin)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The notify program receives the payload as an argument, hooks receive it from stdin.
			if len(args) == 1 {
				return notify(strings.NewReader(args[0]), notification.ParseCodexNotify, send)
			}
			return notify(cmd.InOrStdin(), notification.ParseCodexHook, send)
		},
	}
}
