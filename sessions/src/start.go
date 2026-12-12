package main

import (
	"io/fs"
	"log"
	"net/http"

	"sesss/embed"
)

func main() {
	http.HandleFunc("/inmem", inmemHandler)
	http.HandleFunc("/gorilla", gorillaHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/enc", encHandler)
	http.Handle("/scs", scsHandler())
	http.Handle("/sql", sqlHandler())

	root, _ := fs.Sub(embed.Static, "static")
	http.Handle("/", http.FileServer(http.FS(root)))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
