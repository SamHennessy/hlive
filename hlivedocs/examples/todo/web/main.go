// The to-do list as a website. Everyone who opens it shares one list.
package main

import (
	"embed"
	"flag"
	"log"
	"net/http"
	"time"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
)

//go:embed assets/*
var assets embed.FS

func main() {
	addr := flag.String("addr", "localhost:3000", "address to listen on")
	data := flag.String("data", "todo.json", "file to keep the list in")
	flag.Parse()

	list, err := todo.Open(*data)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/assets/", http.FileServer(http.FS(assets)))
	mux.Handle("/{$}", l.NewPageServer(func() *l.Page { return Page(list) }))

	log.Printf("to-do list: http://%s", *addr)

	// Only for the headers, as a WebSocket stays open
	server := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
