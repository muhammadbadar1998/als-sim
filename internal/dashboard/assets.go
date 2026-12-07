package dashboard

import (
	"embed"
	"io/fs"
)

//go:embed web/*
var embeddedWeb embed.FS

// webFS returns the embedded dashboard files rooted at web/.
func webFS() fs.FS {
	sub, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		panic(err)
	}
	return sub
}

func fsReadFile(fsys fs.FS, name string) ([]byte, error) {
	return fs.ReadFile(fsys, name)
}
