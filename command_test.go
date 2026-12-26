package command_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-jq"
)

func TestJq(t *testing.T) {
	got, err := testable.Test(command.Jq("-c", ".[\"a b\"][] | {n: .}"), "{\"a b\": [1, 2]}\n")
	if want := "{\"n\":1}\n{\"n\":2}\n"; err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}

func TestJq_ExitStatus(t *testing.T) {
	if _, err := testable.Test(command.Jq("--no-such-option"), ""); !errors.Is(err, patterns.ErrSubprocess) {
		t.Errorf("got %v, want ErrSubprocess", err)
	}
}
