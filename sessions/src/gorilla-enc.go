package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
)

var encStore = sessions.NewCookieStore(
	securecookie.GenerateRandomKey(64), // Auth
	securecookie.GenerateRandomKey(32), // Enc
)

func encHandler(w http.ResponseWriter, r *http.Request) {
	const (
		testKey   = "Tweedledum"
		testValue = "Tweedledee"
	)

	store.Options.HttpOnly = true
	// store.Options.Secure = false
	store.Options.MaxAge = 0

	session, err := encStore.Get(r, "gorilla-enc")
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
