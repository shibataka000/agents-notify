package cmd

import (
	"github.com/spf13/cobra"

	"github.com/shibataka000/agent-notify/hooks/claude"
)

func newClaudeCommand(notify NotifyFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "claude",
		Short: "Handle a Claude Code hook from stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return handleHook[claude.InputPayload](cmd.InOrStdin(), "Claude Code", notify)
		},
	}
}
