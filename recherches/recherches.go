package recherches

import (
	"MusicDex/artists"
	"MusicDex/musique"
	"html/template"
	"log"
	"net/http"
	"strings"
)

func RechercheArtist(Nom string) []artists.Artist {

	var resultats []artists.Artist

	Nom = strings.ToLower(strings.TrimSpace(Nom))
	for _, artist := range artists.AllArtists {
		nomArtiste := strings.ToLower(artist.Nom)
		if strings.Contains(nomArtiste, Nom) || strings.Contains(Nom, nomArtiste) {
			resultats = append(resultats, artist)
		}
	}
	return resultats
}

type ResultatsRecherche struct {
	Recherche string
	Artistes  []artists.Artist
	Musique   []artists.Music
}

func RecherchesGeneral(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet || r.URL.Path != "/recherches" {
		http.Error(w, "désolé nous avons rencontrer un problème.", http.StatusNotFound)
		return
	}
	recherche := r.URL.Query().Get("q")
	rechercheMin := strings.ToLower(recherche)

	var resultatsArtistes []artists.Artist
	titreRecherche := rechercheMin
	for _, artiste := range artists.AllArtists {
		nomArtiste := strings.ToLower(artiste.Nom)
		if strings.Contains(rechercheMin, nomArtiste) {
			resultatsArtistes = append(resultatsArtistes, artiste)
			titreRecherche = strings.ReplaceAll(titreRecherche, nomArtiste, "")
		}
	}
	titreRecherche = strings.TrimSpace(titreRecherche)
	resultatsMusiques := RechercheMusique(titreRecherche, 0)
	for _, music := range resultatsMusiques {
		for _, artiste := range artists.AllArtists {
			if music.ArtistID == artiste.ID {
				dejaPresent := false
				for _, present := range resultatsArtistes {
					if present.ID == artiste.ID {
						dejaPresent = true
						break
					}
				}
				if !dejaPresent {
					resultatsArtistes = append(resultatsArtistes, artiste)
				}
				break
			}
		}
	}
	result := ResultatsRecherche{
		Recherche: recherche,
		Artistes:  resultatsArtistes,
		Musique:   resultatsMusiques,
	}
	rep, err := template.ParseFiles("templates/recherches.html")
	if err != nil {
		http.Error(w, "Désolé, nous avons rencontrer un problème durant le chargement.", http.StatusInternalServerError)
		return
	}
	err = rep.Execute(w, result)
	if err != nil {
		log.Println(err)
		return
	}
}
func RechercheMusique(titre string, artistID int) []artists.Music {
	liste, err := musique.ChargerMusiques()
	if err != nil {
		log.Println("Erreur de chargement des musiques :", err)
		return nil
	}
	log.Println("Nombre de musiques chargées :", len(liste))

	var resultat []artists.Music

	titre = strings.ToLower(strings.TrimSpace(titre))

	for _, music := range liste {
		if artistID != 0 && music.ArtistID != artistID {
			continue
		}
		titreMusique := strings.ToLower(music.Titre)
		titreCorrespond := strings.Contains(titreMusique, titre) || strings.Contains(titre, titreMusique)
		if titre != "" && titreCorrespond {
			resultat = append(resultat, music)
		}
	}
	log.Println("Nombre de résultats trouvés :", len(resultat))
	return resultat
}
