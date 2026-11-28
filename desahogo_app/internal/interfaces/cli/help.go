package cli

import (
	"fmt"
	"strings"
)

func mainHelp() string {
	var b strings.Builder
	b.WriteString(`desahogo - see what is eating your disk and free up space safely.

Usage:
  desahogo <command> [options]

Commands:
`)
	for _, c := range commands() {
		fmt.Fprintf(&b, "  %-11s %s\n", c.name, c.summary)
	}
	b.WriteString(`
Nothing is deleted permanently from the command line: cleaning only moves
items to the Trash, and only with --yes. Without --yes every command is a dry
run. It never prompts and never uses the network.

Exit codes: 0 ok, 1 error (also when some items could not be moved),
2 usage error.
Run "desahogo help <command>" for the options and examples of a command.
`)
	return b.String()
}

const versionHelp = `Print the version.

Usage:
  desahogo version

Examples:
  desahogo version
`

const helpHelp = `Show help for a command.

Usage:
  desahogo help [command]

Examples:
  desahogo help clean
`
