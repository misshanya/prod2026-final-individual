package swaggerui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed *
var dist embed.FS

func Handler() http.Handler {
	f, err := fs.Sub(dist, ".")
	if err != nil {
		panic(err) // TODO: return err
	}

	return http.FileServer(http.FS(f))
}
