//go:build darwin

package notify

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

type recordingRunner struct {
	ran []recommendation.Command
	err error
}

func (r *recordingRunner) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }

func (r *recordingRunner) Run(_ context.Context, cmd recommendation.Command) (ports.CommandOutput, error) {
	r.ran = append(r.ran, cmd)
	return ports.CommandOutput{}, r.err
}

func TestNotifierPassesTextsAsArgumentsNotScript(t *testing.T) {
	r := &recordingRunner{}
	n := Notifier{Runner: r}
	title, msg := `Low "disk" space`, `Only 9 GB free\" & do shell script "rm"`
	if err := n.Notify(context.Background(), title, msg); err != nil {
		t.Fatal(err)
	}
	want := []recommendation.Command{{
		Name: "osascript",
		Args: []string{
			"-e", "on run argv",
			"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
			"-e", "end run",
			title, msg,
		},
	}}
	if !reflect.DeepEqual(r.ran, want) {
		t.Fatalf("ran %#v\nwant %#v", r.ran, want)
	}
}

func TestNotifierReturnsRunnerErrors(t *testing.T) {
	r := &recordingRunner{err: errors.New("osascript exited with status 1")}
	if err := (Notifier{Runner: r}).Notify(context.Background(), "a", "b"); err == nil {
		t.Fatal("want the runner error")
	}
}
