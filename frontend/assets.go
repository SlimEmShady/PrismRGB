package frontend

import (
	"embed"
	"io/fs"
)

//go:embed dist
var web embed.FS

func Files() (fs.FS, error) { return fs.Sub(web, "dist") }
