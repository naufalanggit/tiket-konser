package main

import (
    "embed"
    "net/http"
)

//go:embed static
var staticFS embed.FS

func init() {
    http.Handle("/static/", http.FileServer(http.FS(staticFS)))
}
