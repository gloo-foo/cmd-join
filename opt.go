package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Join].
type Option = gloo.Option[Settings]

// JoinSeparator is the text between two fields (-t). The empty separator is the
// default: see J2 and J3 of [Join].
type JoinSeparator string

// Settings is what the options of one [Join] call select.
type Settings struct {
	separator JoinSeparator
}

// Configure returns the settings with v in effect.
func (v JoinSeparator) Configure(s Settings) Settings { s.separator = v; return s }
