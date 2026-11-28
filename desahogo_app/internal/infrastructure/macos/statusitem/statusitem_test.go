//go:build darwin

package statusitem

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestStatusActionsReachTheHandler(t *testing.T) {
	got := make(chan string, 4)
	SetStatusActionHandler(func(a string) { got <- a })
	defer SetStatusActionHandler(nil)
	for i, want := range []string{StatusActionOpen, StatusActionQuickClean, StatusActionScan, StatusActionQuit} {
		dispatchStatusAction(i)
		select {
		case a := <-got:
			if a != want {
				t.Fatalf("action %d = %q, want %q", i, a, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("action %d never reached the handler", i)
		}
	}
}

func TestUnknownStatusActionsAreIgnored(t *testing.T) {
	called := make(chan string, 1)
	SetStatusActionHandler(func(a string) { called <- a })
	defer SetStatusActionHandler(nil)
	dispatchStatusAction(-1)
	dispatchStatusAction(9)
	select {
	case a := <-called:
		t.Fatalf("unexpected action %q", a)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestStatusTextIsValidUTF8WithoutNUL(t *testing.T) {
	cases := map[string]string{
		"12.3 GB free":       "12.3 GB free",
		"Libre: 5 GB · ñ":    "Libre: 5 GB · ñ",
		"bad\xff\xfebytes":   "bad�bytes",
		"cut\x00here":        "cuthere",
		"":                   "",
		"\xc3":               "�",
		"mixed\x00\xffend\n": "mixed�end\n",
	}
	for in, want := range cases {
		got := statusText(in)
		if got != want || !utf8.ValidString(got) || strings.ContainsRune(got, 0) {
			t.Errorf("statusText(%q) = %q, want %q", in, got, want)
		}
	}
}
