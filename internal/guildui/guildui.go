// Package guildui holds the files the guild page runs (docs/plans/guild-p1.md, G7): the map
// (worldgen.js, a copy of the map test's, kept equal by a test; guildmap.js), the lane
// (stage.js, lane.js, from the live fight test) and the page (guild.js). The pages only draw and
// send choices; the server decides everything.
package guildui

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"sync"
)

//go:embed static
var static embed.FS

// Version is a hash of the files: the page loads them from /guild/v/<version>/, so a release
// changes every URL and no browser runs old scripts against a new server.
var Version = sync.OnceValue(func() string {
	h := sha256.New()
	err := fs.WalkDir(static, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := static.ReadFile(p)
		h.Write([]byte(p))
		h.Write(b)
		return err
	})
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

// Static is the page's files, at the root.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
