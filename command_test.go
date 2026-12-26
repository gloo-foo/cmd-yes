package command_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-yes"
)

func collect(ctx context.Context, source gloo.Source[[]byte]) ([]string, error) {
	items, err := gloo.Collect(ctx, source.Stream(ctx))
	lines := make([]string, len(items))
	for i, item := range items {
		lines[i] = string(item)
	}
	return lines, err
}

func TestYes(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		options []command.Option
		want    []string
	}{
		{name: "Y1 the default", options: []command.Option{command.YesCount(2)}, want: []string{"y", "y"}},
		{name: "Y1 a text", options: []command.Option{command.YesText("a b"), command.YesCount(1)}, want: []string{"a b"}},
		{name: "Y1 an empty text", options: []command.Option{command.YesText(""), command.YesCount(2)}, want: []string{"", ""}},
		{name: "Y2 zero lines", options: []command.Option{command.YesCount(0)}},
		{name: "Y2 a negative count", options: []command.Option{command.YesCount(-1)}, wantErr: command.ErrNegativeCount},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := command.Yes(tt.options...)
			for range 2 {
				got, err := collect(t.Context(), source)
				if !errors.Is(err, tt.wantErr) || !slices.Equal(got, tt.want) {
					t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
				}
			}
		})
	}
}

func TestYesEndsWhenTheConsumerStops(t *testing.T) {
	endless := command.Yes(command.YesText("a")).Stream(t.Context())
	items, err := gloo.Collect(t.Context(), patterns.Take[[]byte](1000).Execute(t.Context(), endless))
	if err != nil || len(items) != 1000 || string(items[999]) != "a" {
		t.Errorf("Y3: got %d lines, %v, want 1000 lines", len(items), err)
	}
}

func TestYesOutputsCopies(t *testing.T) {
	items, err := gloo.Collect(t.Context(), command.Yes(command.YesText("ab"), command.YesCount(2)).Stream(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	items[0][0] = 'X'
	if string(items[1]) != "ab" {
		t.Errorf("Y4: the second line = %q, want %q", items[1], "ab")
	}
}
