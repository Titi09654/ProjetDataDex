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

	Style string

	Pays string

	Vues int
}

type Filtres struct {
	Pays []string

	Style string

	Genre string

	MotCle string

	MinVues int

	TrierPar string
}

type ReponseYouTube struct {
	Items []struct {
		Snippet struct {
			Titre string `json:"title"`
		} `json:"snippet"`

		Statistiques struct {
			NbVues string `json:"viewCount"`
		} `json:"statistics"`
	} `json:"items"`
}

func musiquesParPays(cle, pays string) []Morceau {

	lien := fmt.Sprintf("https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics&chart=mostPopular&videoCategoryId=10&maxResults=10&regionCode=%s&key=%s", pays, cle)

	reponse, err := http.Get(lien)

	if err != nil {

		return nil

	}

	defer reponse.Body.Close()

	var donnees ReponseYouTube

	if err := json.NewDecoder(reponse.Body).Decode(&donnees); err != nil {

		return nil

	}

	var liste []Morceau

	for _, element := range donnees.Items {

		vues, _ := strconv.Atoi(element.Statistiques.NbVues)

		liste = append(liste, Morceau{

			Titre: element.Snippet.Titre,

			Style: "musique",

			Pays: pays,

			Vues: vues,
		})

	}

	return liste

}

func filtrerMusiques(liste []Morceau, filtres Filtres) []Morceau {

	var resultat []Morceau

	for _, m := range liste {

		if len(filtres.Pays) > 0 && !dansListe(filtres.Pays, m.Pays) {

			continue

		}

		if filtres.Style != "" && !strings.EqualFold(m.Style, filtres.Style) {

			continue

		}

		if filtres.Genre != "" && !strings.Contains(strings.ToLower(m.Titre), strings.ToLower(filtres.Genre)) {

			continue

		}

		if filtres.MotCle != "" && !strings.Contains(strings.ToLower(m.Titre), strings.ToLower(filtres.MotCle)) {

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

func main() {

	cle := os.Getenv("YOUTUBE_API_KEY")

	if cle == "" {

		fmt.Println("Il manque YOUTUBE_API_KEY")

		return

	}

	filtres := Filtres{

		Pays: []string{"FR", "US", "JP"},

		Style: "musique",

		Genre: "",

		MotCle: "",

		MinVues: 50000,

		TrierPar: "vues",
	}

	var morceaux []Morceau

	for _, pays := range filtres.Pays {

		morceaux = append(morceaux, musiquesParPays(cle, pays)...)

	}

	fmt.Println(filtrerMusiques(morceaux, filtres))

}
