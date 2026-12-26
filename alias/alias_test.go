package alias_test

import (
	"testing"

	"github.com/gloo-foo/testable"

	jq "github.com/gloo-foo/cmd-jq/alias"
)

func TestAlias(t *testing.T) {
	got, err := testable.Test(jq.Jq("-c", ".[\"a b\"][] | {n: .}"), "{\"a b\": [1, 2]}\n")
	if want := "{\"n\":1}\n{\"n\":2}\n"; err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
