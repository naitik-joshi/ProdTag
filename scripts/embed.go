// Package scripts carries the shell hooks that ProdTag installs.
package scripts

import "embed"

//go:embed prodtag.zsh prodtag.bash prodtag.ps1
var Files embed.FS
