package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/zerodha/simplesessions/stores/memory/v3"
	"github.com/zerodha/simplesessions/v3"
)

var sessMgr *simplesessions.Manager

const (
	testKey   = "abc123"
	testValue = "Preved, Medved!"
)

func inmemHandler(w http.ResponseWriter, r *http.Request) {
	sess, err := sessMgr.Acquire(nil, r, w)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if r.URL.Query().Has("get") { // ?get
		val, err := sess.String(sess.Get(testKey))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "Got: %v = %v [%v]", testKey, testValue, val == testValue)
	} else { // ?set
		err = sess.Set(testKey, testValue)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "Success: %v := %v", testKey, testValue)
	}
}

func getCookie(name string, r interface{}) (*http.Cookie, error) {
	rd := r.(*http.Request)
	cookie, err := rd.Cookie(name)
	if err != nil {
		return nil, err
	}

	return cookie, nil
}

func setCookie(cookie *http.Cookie, w interface{}) error {
	wr := w.(http.ResponseWriter)
	http.SetCookie(wr, cookie)
	return nil
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `
	<h1>Sessions Playground</h1>
	<li>In-memory SimpleSession: <a href=/inmem?set>Set</a>, <a href=/inmem?get>Get</a>...
	`)
}

func main() {
	sessMgr = simplesessions.New(simplesessions.Options{
		EnableAutoCreate: true,
		Cookie: simplesessions.CookieOptions{
			Name: "ss-mem",
		},
	})
	sessMgr.UseStore(memory.New())
	sessMgr.SetCookieHooks(getCookie, setCookie)

	http.HandleFunc("/inmem", inmemHandler)
	http.HandleFunc("/", homeHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
