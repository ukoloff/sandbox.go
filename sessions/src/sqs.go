package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"net/http"

	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

var sqlManager *scs.SessionManager

func sqlInit() {
	if sqlManager != nil {
		return
	}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	db.Exec(schema)

	sqlManager = scs.New()
	sqlManager.Store = sqlite3store.New(db)

	sqlManager.Cookie.Name = "scs-sqlite"
	sqlManager.Cookie.HttpOnly = true
	sqlManager.Cookie.Persist = false
}

func sqlHandle(w http.ResponseWriter, r *http.Request) {
	const (
		testKey   = "Чук"
		testValue = "Гек"
	)
	if r.URL.Query().Has("get") { // ?get
		val := sqlManager.GetString(r.Context(), testKey)
		fmt.Fprintf(w, "Got: %v = %v [%v]", testKey, val, val == testValue)
	} else { // ?set
		sqlManager.Put(r.Context(), testKey, testValue)
		fmt.Fprintf(w, "Success: %v := %v", testKey, testValue)
	}
}

func sqlHandler() http.Handler {
	sqlInit()
	return sqlManager.LoadAndSave(http.HandlerFunc(sqlHandle))
}
