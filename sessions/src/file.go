package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
)

var fileStore = sessions.NewFilesystemStore("",
	securecookie.GenerateRandomKey(64), // Auth
)

func fileHandler(w http.ResponseWriter, r *http.Request) {
	const (
		testKey   = "Тарапунька"
		testValue = "Штепсель"
	)

	fileStore.Options.HttpOnly = true
	fileStore.Options.MaxAge = 0

	session, err := fileStore.Get(r, "gorilla-file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if r.URL.Query().Has("get") { // ?get
		val := session.Values[testKey]
		fmt.Fprintf(w, "Got: %v = %v [%v]", testKey, val, val == testValue)
	} else { // ?set
		session.Values[testKey] = testValue
		err = session.Save(r, w)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Success: %v := %v", testKey, testValue)
	}
}
