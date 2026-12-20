// Package hooks holds the Claude Code hook scripts and their installers. The game server
// serves them (internal/server) so a colleague installs with one command.
package hooks

import "embed"

// Files are the scripts as the server serves them; the installers' "__TW_URL__" is replaced
// with the server's public address.
//
//go:embed tw-hook.sh tw-hook.ps1 install.sh install.ps1
var Files embed.FS
