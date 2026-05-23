package example

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"rajeshjaga/backend/example"
)

func Example(w http.ResponseWriter, r *http.Request) {
	random := rand.Intn(5)
	returnmessage := fmt.Sprintf("random number %d\n", random)
	fmt.Printf("we have hit write\n")
	io.WriteString(w, returnmessage)
	example.MutateData(_, random)
}

func Fetech(w http.ResponseWriter, r *http.Request) {
	example.QueryData
	fmt.Printf("we have hit write\n")
	io.WriteString(w, returnmessage)
}
