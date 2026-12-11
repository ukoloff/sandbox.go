package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/inmem", inmemHandler)
	http.HandleFunc("/", homeHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `
	<h1>Sessions Playground</h1>
	<li>In-memory SimpleSession: <a href=/inmem?set>Set</a>, <a href=/inmem?get>Get</a>...
	`)
}
