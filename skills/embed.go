// Package skills embeds the ohmygo agent skill (SKILL.md, references, assets)
// so the single ohmygo binary can install it and scaffold from it.
package skills

import "embed"

// FS contains the ohmygo/ skill directory.
//
//go:embed all:ohmygo
var FS embed.FS

// Root is the directory name of the skill inside FS.
const Root = "ohmygo"
