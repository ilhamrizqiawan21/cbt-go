// Package web menyimpan aset statis dan template antarmuka.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var static embed.FS

// Static mengembalikan isi folder web/static.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
