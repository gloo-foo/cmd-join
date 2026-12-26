package alias_test

import (
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"

	join "github.com/gloo-foo/cmd-join/alias"
)

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so the test checks the output of each name.
func TestAlias(t *testing.T) {
	options := []join.Option{join.Separator(",")}
	got, err := testable.TestLines(join.Join(gloo.SliceSource([][]byte{[]byte("a b,x")}), options...), "a b,1\n")
	if err != nil || !slices.Equal(got, []string{"a b,1,x"}) {
		t.Errorf("got %q, %v", got, err)
	}
}
