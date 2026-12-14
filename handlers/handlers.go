package handlers

import (
	"MusicDex/artists"
	"MusicDex/favoris"
	"MusicDex/filtres"
	"MusicDex/musique"
	"MusicDex/recherches"
	"MusicDex/wikipedia"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type PageMusique struct {
	Nom     string
	Musique []artists.Music
	ID      int
}

func ArtistMusic(w http.ResponseWriter, r *http.Request) {
	chemin := r.URL.Path
	supprimer := "/artist/music/"
	id := strings.TrimPrefix(chemin, supprimer)
	inte, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Nous avons rencontré un problème, désolé", http.StatusInternalServerError)
		return
	}
	for _, artist := range artists.AllArtists {
		if inte == artist.ID {
			listMusic, err := musique.ChargerMusiques()
			if err != nil {
				http.Error(w, "Erreur lors du chargement des musiques", http.StatusInternalServerError)
				return
			}
			var musiquesArtiste []artists.Music

			for _, m := range listMusic {
				if m.ArtistID == artist.ID {
					musiquesArtiste = append(musiquesArtiste, m)
				}
			}
			parametres := r.URL.Query()

			minVues, _ := strconv.ParseUint(parametres.Get("minVues"), 10, 64)
			var annees []int

			for _, annee := range parametres["annees"] {
				valeur, err := strconv.Atoi(annee)
				if err != nil {
					continue
				}
				annees = append(annees, valeur)
			}
			filtre := filtres.Filtres{
				MotCle:  parametres.Get("motCle"),
				Annees:  annees,
				MinVues: uint(minVues),
			}
			musiquesArtiste = filtres.FiltreMusic(musiquesArtiste, filtre)
			Music := PageMusique{
				Nom:     artist.Nom,
				ID:      artist.ID,
				Musique: musiquesArtiste,
			}

			repo, err := template.ParseFiles("templates/MusiqueArtiste.html")
			if err != nil {
				http.Error(w, "Désolé nous avons rencontré un problème lors du chargement.", http.StatusInternalServerError)
				fmt.Println(err)
				return
			}
			err = repo.Execute(w, Music)
			if err != nil {
				http.Error(w, "Nous avons rencontrer un problème désolé", http.StatusInternalServerError)
				return
			}
			return
		}
	}
	http.Error(w, "Page introuvable", http.StatusNotFound)
}

func ArtistDetail(w http.ResponseWriter, r *http.Request) {
	requ := r.URL.Path
	suppr := "/artist/"
	nb := strings.TrimPrefix(requ, suppr)

	rep, err := strconv.Atoi(nb)
	if err != nil {
		http.Error(w, "L'artiste n'existe pas", http.StatusBadRequest)
		return
	}
	for i, artist := range artists.AllArtists {
		if rep == artist.ID {
			if artist.Biographie == "" {
				bio := wikipedia.TitreWiki(artist.Nom, "")
				artists.AllArtists[i].Biographie = wikipedia.BioWiki(bio)
			}
			l, err := template.ParseFiles("templates/artist.html")
			if err != nil {
				http.Error(w, "Nous avons rencontré un problème, desolé", http.StatusInternalServerError)
				return
			}
			fmt.Println(artist.Photo)
			err = l.Execute(w, artists.AllArtists[i])
			if err != nil {
				http.Error(w, "Nous avons rencontré un problème, desolé", http.StatusInternalServerError)
				return
			}
			return
		}
	}
	http.Error(w, "Page introuvable", http.StatusNotFound)
}

func RechercheMusic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	artistID, err := strconv.Atoi(r.URL.Query().Get("artistID"))
	if err != nil {
		http.Error(w, "Identifiant l'artiste invalide", http.StatusBadRequest)
		return
	}

	titre := r.URL.Query().Get("q")
	if strings.TrimSpace(titre) == "" {
		http.Error(w, "Veuillez saisir un titre", http.StatusBadRequest)
		return
	}

	for _, artist := range artists.AllArtists {
		if artist.ID == artistID {
			musiques := recherches.RechercheMusique(titre, artistID)

			page := PageMusique{
				Nom:     artist.Nom,
				ID:      artist.ID,
				Musique: musiques,
			}

			repo, err := template.ParseFiles("templates/MusiqueArtiste.html")
			if err != nil {
				http.Error(w, "Erreur lors du  chargement de la page", http.StatusInternalServerError)
				return
			}

			if err := repo.Execute(w, page); err != nil {
				fmt.Println(err)
			}
			return
		}
	}

	http.Error(w, "Artiste introuvable", http.StatusNotFound)
}

func AjouterFavoriHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Identifiant invalide.", http.StatusBadRequest)
		return
	}
	existe := false

	for _, artiste := range artists.AllArtists {
		if artiste.ID == id {
			existe = true
			break
		}
	}
	if !existe {
		http.Error(w, "Artiste introuvable", http.StatusNotFound)
		return
	}
	err = favoris.AjouterFavori(id)
	if err != nil {
		http.Error(w, "Impossible d'ajouter aux favoris", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/collection", http.StatusSeeOther)
}
func RetirerFavoriHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Identifiant invalide", http.StatusBadRequest)
		return
	}
	err = favoris.SupprimerFavori(id)
	if err != nil {
		log.Println("Erreur lors de la suppression du favori :", err)
		http.Error(w, "Impossible de retirer ce favori", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}
