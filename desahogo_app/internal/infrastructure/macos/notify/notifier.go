//go:build darwin

package notify

import (
	"context"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/monitor"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// notificationScript is fixed; the title and message reach it as run handler
// arguments, so no text is ever parsed as AppleScript.
var notificationScript = []string{
	"-e", "on run argv",
	"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
	"-e", "end run",
}

// Notifier implements application.Notifier with osascript, run through the
// allowlisted command runner without a shell.
type Notifier struct {
	Runner ports.CommandRunner
}

var _ monitor.Notifier = Notifier{}

// Notify shows a macOS notification.
func (n Notifier) Notify(ctx context.Context, title, message string) error {
	args := append(append([]string{}, notificationScript...), title, message)
	_, err := n.Runner.Run(ctx, recommendation.Command{Name: "osascript", Args: args})
	return err
}
