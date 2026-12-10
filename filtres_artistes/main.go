package main

import (
	"encoding/json"

	"fmt"

	"net/http"

	"os"

	"sort"

	"strconv"

	"strings"
)

type Morceau struct {
	Titre string

	Artiste string

	Genre string

	Style string

	Pays string

	Annee int

	Vues int
}

type Filtres struct {
	Artiste string

	Pays []string

	Genre string

	Style string

	MotCle string

	Annee int

	MinVues int

	TrierPar string
}

type ReponseYouTube struct {
	Items []struct {
		Snippet struct {
			Titre string `json:"title"`

			Chaine string `json:"channelTitle"`

			Description string `json:"description"`

			Tags []string `json:"tags"`

			DatePubli string `json:"publishedAt"`
		} `json:"snippet"`

		Statistiques struct {
			NbVues string `json:"viewCount"`
		} `json:"statistics"`
	} `json:"items"`
}

func extraireAnnee(datePubli string) int {

	if len(datePubli) < 4 {

		return 0

	}

	annee, _ := strconv.Atoi(datePubli[:4])

	return annee

}

func detecterGenre(titre, description string, tags []string) string {

	texte := strings.ToLower(titre + " " + description + " " + strings.Join(tags, " "))

	genres := []string{"rap", "pop", "rock", "electro", "rnb", "jazz", "afro"}

	for _, g := range genres {

		if strings.Contains(texte, g) {

			return g

		}

	}

	return "autre"

}

func recupererCatalogue(cle string, paysDisponibles []string) []Morceau {

	var catalogue []Morceau

	for _, pays := range paysDisponibles {

		lien := fmt.Sprintf("https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics&chart=mostPopular&videoCategoryId=10&maxResults=25&regionCode=%s&key=%s", pays, cle)

		reponse, err := http.Get(lien)

		if err != nil {

			continue

		}

		var donnees ReponseYouTube

		err = json.NewDecoder(reponse.Body).Decode(&donnees)

		reponse.Body.Close()

		if err != nil {

			continue

		}

		for _, element := range donnees.Items {

			vues, _ := strconv.Atoi(element.Statistiques.NbVues)

			catalogue = append(catalogue, Morceau{

				Titre: element.Snippet.Titre,

				Artiste: element.Snippet.Chaine,

				Genre: detecterGenre(element.Snippet.Titre, element.Snippet.Description, element.Snippet.Tags),

				Pays: pays,

				Annee: extraireAnnee(element.Snippet.DatePubli),

				Vues: vues,
			})

		}

	}

	return catalogue

}

func filtrerMusiques(liste []Morceau, filtres Filtres) []Morceau {

	var resultat []Morceau

	for _, m := range liste {

		if filtres.Artiste != "" &&

			!strings.Contains(strings.ToLower(m.Artiste), strings.ToLower(filtres.Artiste)) &&

			!strings.Contains(strings.ToLower(m.Titre), strings.ToLower(filtres.Artiste)) {

			continue

		}

		if len(filtres.Pays) > 0 && !dansListe(filtres.Pays, m.Pays) {

			continue

		}

		if filtres.Genre != "" && !strings.EqualFold(m.Genre, filtres.Genre) {

			continue

		}

		if filtres.Style != "" && !strings.Contains(strings.ToLower(m.Titre), strings.ToLower(filtres.Style)) {

			continue

		}

		if filtres.MotCle != "" && !strings.Contains(strings.ToLower(m.Titre), strings.ToLower(filtres.MotCle)) {

			continue

		}

		if filtres.Annee > 0 && m.Annee != filtres.Annee {

			continue

		}

		if m.Vues < filtres.MinVues {

			continue

		}

		resultat = append(resultat, m)

	}

	sort.Slice(resultat, func(i, j int) bool {

		if filtres.TrierPar == "titre" {

			return resultat[i].Titre < resultat[j].Titre

		}

		return resultat[i].Vues > resultat[j].Vues

	})

	return resultat

}

func dansListe(liste []string, valeur string) bool {

	for _, item := range liste {

		if strings.EqualFold(item, valeur) {

			return true

		}

	}

	return false

}

func paginer(liste []Morceau, page int, parPage int) ([]Morceau, int) {

	if page < 1 {

		page = 1

	}

	if parPage < 1 {

		parPage = 10

	}

	nbPages := len(liste) / parPage

	if len(liste)%parPage != 0 {

		nbPages++

	}

	debut := (page - 1) * parPage

	if debut >= len(liste) {

		return []Morceau{}, nbPages

	}

	fin := debut + parPage

	if fin > len(liste) {

		fin = len(liste)

	}

	return liste[debut:fin], nbPages

}

func main() {

	cle := os.Getenv("YOUTUBE_API_KEY")

	if cle == "" {

		fmt.Println("Il manque YOUTUBE_API_KEY")

		return

	}

	pays := []string{"FR", "US", "GB", "DE", "ES", "IT", "BR", "KR", "JP", "CA"}

	catalogue := recupererCatalogue(cle, pays)

	filtres := Filtres{

		Pays: []string{},

		TrierPar: "vues",
	}

	resultats := filtrerMusiques(catalogue, filtres)

	pageMusiques, nbPages := paginer(resultats, 1, 10)

	fmt.Printf("Page 1 / %d\n", nbPages)

	for _, m := range pageMusiques {

		fmt.Printf("- %s | %s | %d vues\n", m.Titre, m.Pays, m.Vues)

	}

}
