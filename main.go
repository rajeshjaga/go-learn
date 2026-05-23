package main

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"rajeshjaga/backened/example"
)

func read_page(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("got / request \n")
	io.WriteString(w, "This is root\n")
}

func fetch(w http.ResponseWriter, r *http.Request) {
	example.Example(w, r)
}
func random_nu(w http.ResponseWriter, r *http.Request) {
	example.Example(w, r)
}

func main() {
	db, err := example.Connect()
	mux := http.NewServeMux()
	mux.HandleFunc("/", read_page)
	mux.HandleFunc("/write", random_nu)
	mux.HandleFunc("/read", fetch)
	log.Fatal(http.ListenAndServe(":3333", mux))
	if err != nil {
		log.Fatal(err)
	}
	db.Close()
}
