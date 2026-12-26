package join_test

import (
	"context"
	"os"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	join "github.com/gloo-foo/cmd-join/alias"
)

// joinFiles writes the output of join for two files.
func joinFiles(first, second gloo.File, options ...join.Option) {
	disk := afero.NewOsFs()
	lines := gloo.ByteFileSource(disk, []gloo.File{first})
	others := gloo.ByteFileSource(disk, []gloo.File{second})
	_, err := gloo.Into(context.Background(), lines, join.Join(others, options...), gloo.ByteWriteTo(os.Stdout))
	if err != nil {
		panic(err)
	}
}

// Key 4 is in names.txt only and key 5 is in scores.txt only, so neither is in
// the output.
func ExampleJoin() {
	// join names.txt scores.txt
	joinFiles("testdata/names.txt", "testdata/scores.txt")
	// Output:
	// 1 Alice 95
	// 2 Bob 87
	// 3 Charlie 92
}

func ExampleJoin_separator() {
	// join -t , csv-left.txt csv-left.txt
	joinFiles("testdata/csv-left.txt", "testdata/csv-left.txt", join.Separator(","))
	// Output:
	// 1,95,95
	// 2,87,87
}
