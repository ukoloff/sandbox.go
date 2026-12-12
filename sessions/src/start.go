package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed static/*
var static embed.FS

func main() {
	http.HandleFunc("/inmem", inmemHandler)
	http.HandleFunc("/gorilla", gorillaHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/enc", encHandler)
	http.Handle("/scs", scsHandler())
	http.Handle("/sql", sqlHandler())

	root, _ := fs.Sub(static, "static")
	http.Handle("/", http.FileServer(http.FS(root)))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
