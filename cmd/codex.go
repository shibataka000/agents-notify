package cmd

import (
	"github.com/spf13/cobra"

	"github.com/shibataka000/agent-notify/hooks/codex"
)

func newCodexCommand(send NotifyFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "codex",
		Short: "Handle a Codex hook from stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notify[codex.InputPayload](cmd.InOrStdin(), "Codex", send)
		},
	}
}
