package guildui

import (
	"bytes"
	"os"
	"testing"
)

// The page's worldgen.js and trees.js are the ones the Go code was checked against
// (internal/guild's fixtures and trees.json are made from the prototype's copies): they must stay
// the same files.
func TestCopiesAreTheTestedOnes(t *testing.T) {
	for _, name := range []string{"worldgen.js", "trees.js", "engine.js"} {
		proto, err := os.ReadFile("../../proto/battle/js/" + name)
		if os.IsNotExist(err) {
			t.Skip("no prototype to compare with")
		} else if err != nil {
			t.Fatal(err)
		}
		mine, err := static.ReadFile("static/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(proto, mine) {
			t.Errorf("static/%s differs from proto/battle/js/%s: copy it over (and rerun the fixtures, internal/guild/gen-trees.mjs)", name, name)
		}
	}
}
