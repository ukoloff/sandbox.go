package main

import (
	"fmt"
	"net/http"

	"github.com/alexedwards/scs/v2"
)

var scsManager *scs.SessionManager

func scsInit() {
	if scsManager != nil {
		return
	}
	scsManager = scs.New()
	scsManager.Cookie.Name = "scs-inmem"
	scsManager.Cookie.HttpOnly = true
}

func scsHandle(w http.ResponseWriter, r *http.Request) {
	const (
		testKey   = "Сиськи"
		testValue = "Масисиськи"
	)
	if r.URL.Query().Has("get") { // ?get
		val := scsManager.GetString(r.Context(), testKey)
		fmt.Fprintf(w, "Got: %v = %v [%v]", testKey, val, val == testValue)
	} else { // ?set
		scsManager.Put(r.Context(), testKey, testValue)
		fmt.Fprintf(w, "Success: %v := %v", testKey, testValue)
	}
}

func scsHandler() http.Handler {
	scsInit()
	return scsManager.LoadAndSave(http.HandlerFunc(scsHandle))
}
