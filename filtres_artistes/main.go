package main

import (
	"encoding/json"

	"fmt"

	"io"

	"net/http"

	"net/url"

	"os"

	"sort"

	"strconv"

	"strings"

	"time"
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

	MinVues int

	TrierPar string
}

type ReponseYouTube struct {
	Items []struct {
		Snippet struct {
			Title string `json:"title"`
		} `json:"snippet"`

		Statistics struct {
			ViewCount string `json:"viewCount"`
		} `json:"statistics"`
	} `json:"items"`
}

func RecupererJSONYouTube(cleAPI string, pays string) ([]byte, error) {

	params := url.Values{}

	params.Set("key", cleAPI)

	params.Set("part", "snippet,statistics")

	params.Set("chart", "mostPopular")

	params.Set("videoCategoryId", "10")

	params.Set("maxResults", "10")

	if pays != "" {

		params.Set("regionCode", strings.ToUpper(pays))

	}

	endpoint := "https://www.googleapis.com/youtube/v3/videos?" + params.Encode()

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(endpoint)

	if err != nil {

		return nil, err

	}

	defer resp.Body.Close()

	corps, err := io.ReadAll(resp.Body)

	if err != nil {

		return nil, err

	}

	if resp.StatusCode != http.StatusOK {

		return nil, fmt.Errorf("statut HTTP %d : %s", resp.StatusCode, string(corps))

	}

	return corps, nil

}

func ConvertirJSONYouTube(jsonBrut []byte, paysDefaut string, styleDefaut string) ([]Morceau, error) {

	var rep ReponseYouTube

	if err := json.Unmarshal(jsonBrut, &rep); err != nil {

		return nil, err

	}

	morceaux := make([]Morceau, 0, len(rep.Items))

	for _, item := range rep.Items {

		vues, _ := strconv.Atoi(item.Statistics.ViewCount)

		morceaux = append(morceaux, Morceau{

			Titre: item.Snippet.Title,

			Style: styleDefaut,

			Pays: paysDefaut,

			Vues: vues,
		})

	}

	return morceaux, nil

}

func paysAutorise(paysMorceau string, paysFiltres []string) bool {

	if len(paysFiltres) == 0 {

		return true

	}

	for _, p := range paysFiltres {

		if strings.EqualFold(paysMorceau, p) {

			return true

		}

	}

	return false

}

func FiltrerEtTrierMusiques(morceaux []Morceau, filtres Filtres) []Morceau {

	resultat := []Morceau{}

	for _, m := range morceaux {

		if !paysAutorise(m.Pays, filtres.Pays) {

			continue

		}

		if filtres.Style != "" && !strings.EqualFold(m.Style, filtres.Style) {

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

func main() {

	cleAPI := os.Getenv("YOUTUBE_API_KEY")

	if cleAPI == "" {

		fmt.Println("Variable YOUTUBE_API_KEY manquante")

		return

	}

	mesFiltres := Filtres{

		Pays: []string{"FR", "US", "JP"},

		Style: "musique",

		MinVues: 50000,

		TrierPar: "vues",
	}

	tousLesMorceaux := []Morceau{}

	for _, codePays := range mesFiltres.Pays {

		jsonYouTube, err := RecupererJSONYouTube(cleAPI, codePays)

		if err != nil {

			fmt.Println("Erreur API YouTube pour", codePays, ":", err)

			continue

		}

		morceauxPays, err := ConvertirJSONYouTube(jsonYouTube, codePays, "musique")

		if err != nil {

			fmt.Println("Erreur lecture JSON pour", codePays, ":", err)

			continue

		}

		tousLesMorceaux = append(tousLesMorceaux, morceauxPays...)

	}

	resultats := FiltrerEtTrierMusiques(tousLesMorceaux, mesFiltres)

	fmt.Println("Résultats :", resultats)

}
