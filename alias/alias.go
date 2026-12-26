// Package alias provides the package name jq for the jq command.
//
//	import jq "github.com/gloo-foo/cmd-jq/alias"
//	jq.Jq("-c", ".items[]")
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-jq"
)

// Arg is an argument of jq.
type Arg = command.JqArg

// Jq runs jq; see the command package.
func Jq(args ...Arg) gloo.Command[[]byte, []byte] { return command.Jq(args...) }
