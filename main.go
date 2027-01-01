// Command agents-notify notifies the user when a coding agent is waiting for input.
package main

import (
	"os"

	"github.com/shibataka000/agents-notify/cmd"
	"github.com/shibataka000/agents-notify/notification"
)

func main() {
	// Exit status 2 is avoided because hooks may treat it as a denial.
	if err := cmd.NewRootCommand(notification.Send).Execute(); err != nil {
		os.Exit(1)
	}
}
