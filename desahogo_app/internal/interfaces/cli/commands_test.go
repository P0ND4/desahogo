package cli

import (
	"strings"
	"testing"
)

func TestEveryCommandIsRegisteredInHelpOrder(t *testing.T) {
	var names []string
	for _, c := range commands() {
		names = append(names, c.name)
	}
	want := "scan clean recommend dupes free version help"
	if got := strings.Join(names, " "); got != want {
		t.Fatalf("commands = %q, want %q", got, want)
	}
}
