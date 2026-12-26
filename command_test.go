package command_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-join"
)

// linesOf returns the lines of text, which are separated by "|".
func linesOf(text string) gloo.Source[[]byte] {
	var lines [][]byte
	for line := range strings.SplitSeq(text, "|") {
		lines = append(lines, []byte(line))
	}
	return gloo.SliceSource(lines)
}

// joined returns the output of Join before its first error, and that error.
func joined(t *testing.T, first, second gloo.Source[[]byte], options ...command.Option) (string, error) {
	t.Helper()
	var lines []string
	for item := range gloo.From(t.Context(), first, command.Join(second, options...)).Chan() {
		if item.Error != nil {
			return strings.Join(lines, "|"), item.Error
		}
		lines = append(lines, string(item.Value))
	}
	return strings.Join(lines, "|"), nil
}

func TestJoin(t *testing.T) {
	comma := []command.Option{command.JoinSeparator(",")}
	tests := []struct {
		name, first, second, want string
		options                   []command.Option
	}{
		{name: "J1 pairs", first: "a 1|b 2", second: "a x|b y", want: "a 1 x|b 2 y"},
		{name: "J1 lines without a partner", first: "a 1|b 2|d 4", second: "b x|c y|e z", want: "b 2 x"},
		{
			name: "J1 more lines with one key", first: "a 1|a 2|b 3", second: "a x|a y|b z",
			want: "a 1 x|a 1 y|a 2 x|a 2 y|b 3 z",
		},
		{name: "J1 all other fields", first: "a 1 2", second: "a x y", want: "a 1 2 x y"},
		{name: "J1 only keys", first: "a", second: "a", want: "a"},
		{name: "J1 the order is that of the bytes", first: "B 1|a 2", second: "B x|a y", want: "B 1 x|a 2 y"},
		{name: "J2 blanks", first: " \ta \t 1  2 ", second: "a\tx", want: "a 1 2 x"},
		{name: "J2 only blanks have an empty key", first: "|a 1", second: "  |a x", want: "|a 1 x"},
		{name: "J2 other space is text", first: "a\u00a0b\rc 1", second: "a\u00a0b\rc x", want: "a\u00a0b\rc 1 x"},
		{
			name:    "J2 the empty separator",
			first:   "a  1",
			second:  "a x",
			options: []command.Option{command.JoinSeparator("")},
			want:    "a 1 x",
		},
		{name: "J3 separator", first: "a b,1|c,2", second: "a b,x|c,y", options: comma, want: "a b,1,x|c,2,y"},
		{name: "J3 empty fields", first: "a,,1,", second: "a,", options: comma, want: "a,,1,,"},
		{name: "J3 the empty key", first: ",1", second: ",x", options: comma, want: ",1,x"},
		{name: "J3 no other fields", first: "a", second: "a,x", options: comma, want: "a,x"},
		{
			name: "J3 one space", first: "a  1", second: "a x",
			options: []command.Option{command.JoinSeparator(" ")}, want: "a  1 x",
		},
		{
			name: "the last option counts", first: "a,1", second: "a,x",
			options: []command.Option{command.JoinSeparator(";"), command.JoinSeparator(",")}, want: "a,1,x",
		},
		{name: "J4 the same other order", first: "9 a|10 b", second: "9 x|10 y", want: "9 a x|10 b y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := joined(t, linesOf(tt.first), linesOf(tt.second), tt.options...)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestJoin_NoInput(t *testing.T) {
	none := gloo.SliceSource[[]byte](nil)
	for _, inputs := range [][]gloo.Source[[]byte]{{none, none}, {none, linesOf("a")}, {linesOf("a"), none}} {
		if got, err := joined(t, inputs[0], inputs[1]); got != "" || err != nil {
			t.Errorf("got %q, %v, want no output", got, err)
		}
	}
}

func TestJoin_NotSorted(t *testing.T) {
	for _, inputs := range [][2]string{{"a 1|c 1|b 2", "a x"}, {"a 1|b 1", "a x|d x|c y"}} {
		got, err := joined(t, linesOf(inputs[0]), linesOf(inputs[1]))
		if !errors.Is(err, patterns.ErrOrder) || got != "a 1 x" {
			t.Errorf("Join of %q: got %q, %v, want the line before the error, and ErrOrder", inputs, got, err)
		}
	}
}

func TestJoin_StopsWithTheConsumer(t *testing.T) {
	one := gloo.Pipe(command.Join(linesOf("a x|b y")), patterns.Take[[]byte](1))
	got, err := gloo.From(t.Context(), linesOf("a 1|b 2"), one).Collect()
	if err != nil ||
		!slices.EqualFunc(got, []string{"a 1 x"}, func(a []byte, b string) bool { return string(a) == b }) {
		t.Errorf("got %q, %v", got, err)
	}
}
