package main

import (
	"log"
	"net/http"

	l "github.com/SamHennessy/hlive"

	"example.com/tips/calculator"
)

func main() {
	http.Handle("/", l.NewPageServer(func() *l.Page { return calculator.Page("web", nil) }))
	http.Handle("/assets/", http.FileServerFS(calculator.Assets))

	log.Println("Listening on http://localhost:3000")

	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}
