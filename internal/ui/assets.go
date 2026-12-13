package ui

import (
	"embed"
	"io/fs"
)

//go:embed public
var content embed.FS

func Assets() fs.FS {
	f, err := fs.Sub(content, "public/dist")
	if err != nil {
		panic(err)
	}
	return f
}
