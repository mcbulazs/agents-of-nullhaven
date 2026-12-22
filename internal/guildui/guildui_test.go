package guildui

import (
	"bytes"
	"os"
	"testing"
)

// The page's worldgen.js is the one the Go map was checked against (internal/guild/testdata/
// gen-world.mjs reads the map test's copy): they must stay the same file.
func TestWorldgenIsTheTestedOne(t *testing.T) {
	proto, err := os.ReadFile("../../proto/battle/js/worldgen.js")
	if os.IsNotExist(err) {
		t.Skip("no map test to compare with")
	} else if err != nil {
		t.Fatal(err)
	}
	mine, err := static.ReadFile("static/worldgen.js")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(proto, mine) {
		t.Fatal("static/worldgen.js differs from proto/battle/js/worldgen.js: copy it over and rerun the world fixtures")
	}
}
