package main

import (
	"MusicDex/artists"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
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

func ArtistDetail(w http.ResponseWriter, r *http.Request) {
	requ := r.URL.Path
	suppr := "/artist/"
	nb := strings.TrimPrefix(requ, suppr)

	rep, err := strconv.Atoi(nb)
	if err != nil {
		http.Error(w, "L'artist n'existe pas", http.StatusBadRequest)
		return
	}
	for _, artist := range artists.AllArtists {
		if rep == artist.ID {
			l, err := template.ParseFiles("templates/artist.html")
			if err != nil {
				http.Error(w, "Nous avons rencontrer un poblème desolé", http.StatusInternalServerError)
				return
			}
			fmt.Println(artist.Photo)
			err = l.Execute(w, artist)
			if err != nil {
				http.Error(w, "Nous avons rencontrer un problème desolé", http.StatusInternalServerError)
				return
			}
			return
		}
	}
	http.Error(w, "Page introuvable", http.StatusNotFound)
}

func Collection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Nous avons rencontrez car la méthode utilisée n'est pas autorisée", http.StatusMethodNotAllowed)
		return
	}
	rep, err := template.ParseFiles("templates/collection.html")
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème pendant le chargement du templates", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, artists.AllArtists)
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème", http.StatusInternalServerError)
		return
	}
}

func main() {

	http.HandleFunc("/artist/", ArtistDetail)
	http.HandleFunc("/collection", Collection)
	http.HandleFunc("/artists", Artistes)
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
