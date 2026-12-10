package main

import (
	"MusicDex/artists"
	"MusicDex/filtres"
	"MusicDex/handlers"
	"MusicDex/recherches"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

const port = ":8080"

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.URL.Path != "/" {
		http.Error(w, "page introuvable", http.StatusNotFound)
		return
	}
	rep, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème pendant le chargement du templates", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, nil)
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème", http.StatusInternalServerError)
		return
	}
}
func Collection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Nous avons rencontrez car la méthode utilisée n'est pas autorisée", http.StatusMethodNotAllowed)
		return
	}
	parametres := r.URL.Query()

	nom := parametres.Get("nom")
	genres := parametres["genre"]
	nationalites := parametres["nationalite"]
	artistesFiltres := filtres.FiltreArtistes(artists.AllArtists, nom, genres, nationalites)

	rep, err := template.ParseFiles("templates/collection.html")
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème pendant le chargement du templates", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, artistesFiltres)
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème", http.StatusInternalServerError)
		return
	}
}

func main() {

	http.HandleFunc("/artist/music/recherche", handlers.RechercheMusic)
	http.HandleFunc("/recherches", recherches.RecherchesGeneral)
	http.HandleFunc("/artist/music/", handlers.ArtistMusic)
	http.HandleFunc("/artist/", handlers.ArtistDetail)
	http.HandleFunc("/collection", Collection)
	http.HandleFunc("/", Home)

	err := artists.LoadArtists()
	if err != nil {
		log.Println(err)
		return
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.Handle("/statics/", http.StripPrefix("/statics/", http.FileServer(http.Dir("statics"))))
	fmt.Println("Le serveur démare sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(port, nil))
}
