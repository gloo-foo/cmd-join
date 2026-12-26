// Package command provides join, which joins the lines of two sorted inputs on
// their first field.
package command

import (
	"bytes"
	"context"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Join joins the lines of its input, which is the first file of join, with the
// lines of second. Both are sorted by the bytes of their first field, the key.
//
//   - J1: The output has one line for each two lines with the same key: the key,
//     the other fields of the first line, and the other fields of the second
//     line. A line without a partner is not in the output.
//   - J2: Without a JoinSeparator, blanks (spaces and tabs) separate the fields.
//     Blanks at the start of a line have no effect, and one space separates the
//     fields of the output.
//   - J3: With a JoinSeparator (-t), each separator ends a field, so fields can
//     be empty. The output has the same separator.
//   - J4: An input that is not sorted fails with [patterns.ErrOrder], as
//     [patterns.Align] defines it for the keys.
//   - J5: Memory depends on the most lines with one key, not on the length of
//     the inputs.
//
// Use gloo.ByteFileSource for a second input that is a file.
func Join(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	aligned := gloo.Pipe(s.groups(), patterns.Align(compareKeys, grouped{lines: second, settings: s}))
	return gloo.Pipe(gloo.Pipe(aligned, patterns.Expand(matches)), patterns.Expand(s.render))
}

// row is the fields of one line.
type row [][]byte

// key returns the first field. A line without fields has an empty key.
func (r row) key() []byte {
	if len(r) == 0 {
		return nil
	}
	return r[0]
}

// rest returns the fields after the key.
func (r row) rest() row {
	if len(r) == 0 {
		return nil
	}
	return r[1:]
}

// group is adjacent rows with one key.
type group []row

// compareKeys orders two groups, which have at least one row.
func compareKeys(a, b group) int { return bytes.Compare(a[0].key(), b[0].key()) }

// match is a row of the first input with the rows of the second one that have
// its key.
type match struct {
	first  row
	second group
}

// matches returns the matches of a pair of groups. A group without a partner
// has no matches, or matches without rows.
func matches(p patterns.Pair[group]) ([]match, error) {
	out := make([]match, len(p.Left))
	for i, first := range p.Left {
		out[i] = match{first: first, second: p.Right}
	}
	return out, nil
}

// render returns the output lines of a match.
func (s Settings) render(m match) ([][]byte, error) {
	out := make([][]byte, len(m.second))
	for i, second := range m.second {
		out[i] = s.join(m.first, second)
	}
	return out, nil
}

// join returns the output line of two rows with the same key.
func (s Settings) join(first, second row) []byte {
	separator := s.separator
	if separator == "" {
		separator = " "
	}
	return bytes.Join(slices.Concat(row{first.key()}, first.rest(), second.rest()), []byte(separator))
}

// split returns the fields of a line.
func (s Settings) split(line []byte) row {
	if s.separator == "" {
		return bytes.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' })
	}
	return bytes.Split(line, []byte(s.separator))
}

// groups cuts lines into the groups of adjacent lines with one key.
func (s Settings) groups() gloo.Command[[]byte, group] {
	return patterns.Scan(func() (func([]byte) ([]group, error), func() ([]group, error)) {
		var current group
		step := func(line []byte) ([]group, error) {
			next := group{s.split(line)}
			if len(current) > 0 && compareKeys(current, next) == 0 {
				current = append(current, next...)
				return nil, nil
			}
			ended := current
			current = next
			return ended.asOutput(), nil
		}
		return step, func() ([]group, error) { return current.asOutput(), nil }
	})
}

// asOutput returns the group as the output of a step: nothing if it is empty.
func (g group) asOutput() []group {
	if len(g) == 0 {
		return nil
	}
	return []group{g}
}

// grouped is a source of the groups of lines.
type grouped struct {
	lines    gloo.Source[[]byte]
	settings Settings
}

// Stream starts the source.
func (g grouped) Stream(ctx context.Context) gloo.Stream[group] {
	return gloo.From(ctx, g.lines, g.settings.groups())
}
