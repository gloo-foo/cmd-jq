package jq_test

import (
	"os"

	gloo "github.com/gloo-foo/framework"

	jq "github.com/gloo-foo/cmd-jq/alias"
)

func ExampleJq() {
	// echo '{"items": [1, {"a": 2}]}' | jq -c '.items[]'
	in := gloo.SliceSource([][]byte{[]byte(`{"items": [1, {"a": 2}]}`)})
	if _, err := gloo.Run(in, gloo.ByteWriteTo(os.Stdout), jq.Jq("-c", ".items[]")); err != nil {
		panic(err)
	}
	// Output:
	// 1
	// {"a":2}
}
