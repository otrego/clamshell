package sgf_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/sgf"
)

// corpusFiles returns the real game records kept in the repository.
func corpusFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, pattern := range []string{
		"../../test-database/*.sgf",
		"../../katalyze/testdata/*.sgf",
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	// CLAMSHELL_SGF_CORPUS may list extra directories (separated like PATH)
	// to check a larger private collection; they are searched recursively.
	for _, dir := range filepath.SplitList(os.Getenv("CLAMSHELL_SGF_CORPUS")) {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && filepath.Ext(path) == ".sgf" {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(files) == 0 {
		t.Fatal("no corpus files found")
	}
	return files
}

func countNodes(g *movetree.MoveTree) (nodes, moves int) {
	g.Root.Traverse(func(n *movetree.Node) {
		nodes++
		if n.Move != nil {
			moves++
		}
	})
	return nodes, moves
}

// TestCorpusRoundTrip parses every real game record in the repository,
// serializes it, parses the result again, and checks that nothing was lost
// and that a second serialization is identical to the first.
func TestCorpusRoundTrip(t *testing.T) {
	for _, file := range corpusFiles(t) {
		t.Run(file, func(t *testing.T) {
			content, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			g, err := sgf.Parse(string(content))
			if err != nil {
				t.Fatalf("parsing: %v", err)
			}
			nodes, moves := countNodes(g)

			out, err := sgf.Serialize(g)
			if err != nil {
				t.Fatalf("serializing: %v", err)
			}
			g2, err := sgf.Parse(out)
			if err != nil {
				t.Fatalf("re-parsing serialized output: %v", err)
			}
			if n2, m2 := countNodes(g2); n2 != nodes || m2 != moves {
				t.Errorf("round trip changed the tree: %d nodes/%d moves, then %d/%d", nodes, moves, n2, m2)
			}
			out2, err := sgf.Serialize(g2)
			if err != nil {
				t.Fatalf("serializing again: %v", err)
			}
			if out != out2 {
				t.Errorf("serialization is not stable across a round trip")
			}
		})
	}
}
