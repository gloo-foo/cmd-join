// Package alias provides unprefixed names for the join command's public API.
//
//	import join "github.com/gloo-foo/cmd-join/alias"
//	join.Join(second, join.Separator(","))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-join"
)

// Option is one setting of [Join].
type Option = command.Option

// Join joins the lines of two sorted inputs; see the command package.
func Join(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	return command.Join(second, options...)
}

// Separator is the -t field separator.
type Separator = command.JoinSeparator
