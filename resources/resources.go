package resources

import (
	"embed"
	"io/fs"
)

//go:embed views lang
var files embed.FS

var (
	Views, _ = fs.Sub(files, "views")
	// Lang holds one JSON dictionary per language code, such as id.json.
	Lang, _ = fs.Sub(files, "lang")
)
