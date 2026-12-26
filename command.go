// Package command provides jq, which runs the program jq as a part of a pipeline.
package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// JqArg is an argument of jq.
type JqArg string

// Jq runs jq with the given arguments. The input of Jq is the standard input
// of jq, and the standard output of jq is the output of Jq. The program gets
// each argument as it is. [patterns.Subprocess] defines the errors.
func Jq(args ...JqArg) gloo.Command[[]byte, []byte] {
	return patterns.Subprocess(patterns.Process{Name: "jq", Args: patterns.Strings[patterns.ProcessArg](args)})
}
