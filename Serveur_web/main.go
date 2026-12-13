package main

import (
	"MusicDex/artists"
	"MusicDex/favoris"
	"MusicDex/filtres"
	"MusicDex/handlers"
	"MusicDex/pagination"
	"MusicDex/recherches"
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

const port = ":8080"

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.URL.Path != "/" {
		http.Error(w, "page introuvable", http.StatusNotFound)
		return
	}
	rep, err := template.ParseFiles("templates/home.html")
	if err != nil {
		log.Println("un", err)
		http.Error(w, "Nous avons rencontrez un problème pendant le chargement du templates", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, nil)
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème", http.StatusInternalServerError)
		return
	}
}

type Donnees struct {
	Artistes       []artists.Artist
	Page           int
	Limite         int
	TotalPages     int
	TotalArtistes  int
	Nom            string
	Genres         []string
	Nationalites   []string
	PagePrecedente int
	PageSuivante   int
}

func Collection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Nous avons rencontrez car la méthode utilisée n'est pas autorisée", http.StatusMethodNotAllowed)
		return
	}
	parametres := r.URL.Query()
	page, err := strconv.Atoi(parametres.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	limite, err := strconv.Atoi(parametres.Get("limite"))
	if err != nil || (limite != 10 && limite != 20 && limite != 30) {
		limite = 10
	}

	nom := parametres.Get("nom")
	genres := parametres["genre"]
	nationalites := parametres["nationalite"]
	artistesFiltres := filtres.FiltreArtistes(artists.AllArtists, nom, genres, nationalites)
	artistesPage, totalPages, pageCorrigee := pagination.PaginerArtistes(artistesFiltres, page, limite)
	page = pageCorrigee
	pagePrecedente := page - 1
	pageSuivante := page + 1
	donnees := Donnees{
		Artistes:       artistesPage,
		Page:           page,
		Limite:         limite,
		TotalPages:     totalPages,
		TotalArtistes:  len(artistesFiltres),
		Nom:            nom,
		Genres:         genres,
		Nationalites:   nationalites,
		PagePrecedente: pagePrecedente,
		PageSuivante:   pageSuivante,
	}

	rep, err := template.ParseFiles("templates/collection.html")
	if err != nil {
		log.Println("un", err)
		http.Error(w, "Nous avons rencontrez un problème pendant le chargement du templates", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, donnees)
	if err != nil {
		http.Error(w, "Nous avons rencontrez un problème", http.StatusInternalServerError)
		return
	}
}

type DonneesFavoris struct {
	Artistes []artists.Artist
}

func PageFavoris(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/favoris" {
		http.Error(w, "page introuvable", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	ids, err := favoris.ChargerFavoris()
	if err != nil {
		log.Println("Erreur chargement favoris :", err)
		http.Error(w, "Impossible de charger les favoris", http.StatusInternalServerError)
		return
	}
	var artistesFavoris []artists.Artist

	for _, artiste := range artists.AllArtists {
		for _, id := range ids {
			if artiste.ID == id {
				artistesFavoris = append(artistesFavoris, artiste)
				break
			}
		}
	}
	donnees := DonneesFavoris{
		Artistes: artistesFavoris,
	}
	rep, err := template.ParseFiles("templates/favoris.html")
	if err != nil {
		log.Println("un", err)
		http.Error(w, "Nous avons rencontrer un problème désolé.", http.StatusInternalServerError)
		return
	}
	var contenu bytes.Buffer

	err = rep.Execute(&contenu, donnees)
	if err != nil {
		log.Println("Erreur template Favoris :", err)
		http.Error(w, "Erreur pendant l'affichage des favoris", http.StatusInternalServerError)
		return
	}

	w.Write(contenu.Bytes())
}
func Apropos(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/apropos" {
		http.Error(w, "Page introuvable", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Désolé, La méthode utilisé n'est pas acceptable", http.StatusMethodNotAllowed)
		return
	}
	resl, err := template.ParseFiles("templates/apropos.html")
	if err != nil {
		http.Error(w, "Nous avons rencontrer un problème", http.StatusInternalServerError)
		return
	}
	err = resl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Nous avons un problème", http.StatusInternalServerError)
		log.Println(err)
	}
}

func main() {

	http.HandleFunc("/apropos", Apropos)
	http.HandleFunc("/favoris/retirer", handlers.RetirerFavoriHandler)
	http.HandleFunc("/favoris/ajouter", handlers.AjouterFavoriHandler)
	http.HandleFunc("/favoris", PageFavoris)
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
	http.Handle("/statics/", http.StripPrefix("/statics/", http.FileServer(http.Dir("./statics"))))
	fmt.Println("Le serveur démare sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(port, nil))
}
