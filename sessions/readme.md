# Sessions

Test various sessions internals

+ https://github.com/gorilla/sessions
+ https://github.com/alexedwards/scs
+ https://github.com/zerodha/simplesessions

## CGO
To compile
[go-sqlite3](https://github.com/mattn/go-sqlite3)
`gcc` is needed.
On Windows simply:
```sh
scoop install mingw
```

## SQLite

- https://github.com/mattn/go-sqlite3 - cgo hence slow compilations
- https://pkg.go.dev/modernc.org/sqlite - native replacement
