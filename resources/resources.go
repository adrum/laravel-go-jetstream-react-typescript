package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// @chisel-terms

//go:embed markdown
var markdown embed.FS

// Markdown holds the terms of service and privacy policy.
var Markdown, _ = fs.Sub(markdown, "markdown")

// @end-chisel-terms
