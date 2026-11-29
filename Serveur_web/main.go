package main

import (
	"MusicDex/artists"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

const port = ":8080"

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.URL.Path != "/" {
		http.Error(w, "page introuvable", http.StatusNotFound)
		return
	}
	fmt.Fprintln(w, "Bonjour Boss")
}

func Artistes(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet || r.URL.Path != "/artists" {
		http.Error(w, "page introuvable", http.StatusNotFound)
		return
	}
	err := json.NewEncoder(w).Encode(artists.Artists)
	if err != nil {
		log.Println(err)
	}
	w.Header().Set("Content-type", "Application/json")
}

func main() {

	http.HandleFunc("/artists", Artistes)
	http.HandleFunc("/", Home)

	fmt.Println("Le serveur démare sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(port, nil))
}
