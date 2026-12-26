package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Yes]. The options are [YesText] and [YesCount].
type Option = gloo.Option[Settings]

// YesText is the line to repeat. Default: "y".
type YesText string

// YesCount is the number of lines. Without it, the output has no end.
type YesCount int

// Settings is what the options of one [Yes] call select.
type Settings struct {
	text      YesText
	count     YesCount
	isCounted bool
}

// Configure sets the line to repeat.
func (v YesText) Configure(s Settings) Settings { s.text = v; return s }

// Configure sets the number of lines.
func (v YesCount) Configure(s Settings) Settings { s.count, s.isCounted = v, true; return s }

// hasLine reports whether line n, counted from 0, is part of the output.
func (s Settings) hasLine(n YesCount) bool { return !s.isCounted || n < s.count }
