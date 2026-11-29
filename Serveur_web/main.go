package main

import (
	"fmt"
	"log"
	"net/http"
)

const port = ":8080"

func main() {

	fmt.Println("Le serveur démare sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(port, nil))
}
