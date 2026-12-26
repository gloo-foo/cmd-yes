// Package command provides yes, which repeats a line.
package command

import (
	"context"

	gloo "github.com/gloo-foo/framework"
)

// ErrNegativeCount is the error of a run whose count is below zero.
const ErrNegativeCount gloo.Error = "yes: the count is negative"

// defaultText is the line without an option.
const defaultText YesText = "y"

// Yes is a source that repeats a line.
//
//   - Y1: The line is YesText, which can be empty. Without YesText it is "y".
//   - Y2: YesCount(n) outputs n lines. YesCount(0) outputs nothing, and a
//     negative count fails with ErrNegativeCount.
//   - Y3: Without YesCount, the output ends when the consumer stops.
//   - Y4: Each line is a copy, so a consumer can change it.
func Yes(options ...Option) gloo.Source[[]byte] {
	return source{settings: gloo.Configure(Settings{text: defaultText}, options...)}
}

// source is the stream of one [Yes] call. It is a value, so it can run again.
type source struct{ settings Settings }

// Stream starts the lines.
func (s source) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
		if s.settings.count < 0 {
			sendErr(ErrNegativeCount.With(nil, "count", int(s.settings.count)))
			return
		}
		for n := YesCount(0); s.settings.hasLine(n); n++ {
			if !send([]byte(s.settings.text)) {
				return
			}
		}
	})
}
