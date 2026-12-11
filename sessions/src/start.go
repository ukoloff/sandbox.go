package main

import (
	"io/fs"
	"log"
	"net/http"

	"sesss/embed"
)

func main() {
	http.HandleFunc("/inmem", inmemHandler)
	root, _ := fs.Sub(embed.Static, "static")
	http.Handle("/", http.FileServer(http.FS(root)))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
