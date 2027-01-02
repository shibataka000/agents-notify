// Command agent-notify sends desktop notifications for the hooks of coding agents.
package main

import (
	"os"

	"github.com/gen2brain/beeep"

	"github.com/shibataka000/agent-notify/cmd"
)

func main() {
	// Exit status 2 is avoided because hooks may treat it as a denial.
	if err := cmd.NewRootCommand(notify).Execute(); err != nil {
		os.Exit(1)
	}
}

// notify shows a notification on the desktop.
func notify(appName, title, message string) error {
	beeep.AppName = appName
	return beeep.Notify(title, message, "")
}
