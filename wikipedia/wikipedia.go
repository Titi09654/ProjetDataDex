package wikipedia

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type WikiResponse struct {
	Extract string `json:"extract"`
}
type WikiRecherche struct {
	Title  string `json:"title"`
	PageID int    `json:"pageid"`
}
type Query struct {
	Search []WikiRecherche
}
type WikiReponseRecherche struct {
	Query Query `json:"query"`
}

func BioWiki(Nom string) string {
	var wiki WikiResponse

	security := url.PathEscape(Nom)

	url := fmt.Sprintf("https://fr.wikipedia.org/api/rest_v1/page/summary/%s", security)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	req.Header.Set("User-Agent", "MusicDex/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println(resp.Status)
		return ""
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	err = json.Unmarshal(body, &wiki)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	return wiki.Extract
}

func TitreWiki(Nom string, Categorie string) string {

	var wiki WikiReponseRecherche

	recherche := Nom

	if Categorie != "" {
		recherche = Nom + " " + Categorie
	}

	Name := url.QueryEscape(recherche)

	apiURL := fmt.Sprintf(
		"https://fr.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s&format=json",
		Name,
	)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	req.Header.Set("User-Agent", "MusicDex/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println(resp.Status)
		return ""
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	err = json.Unmarshal(body, &wiki)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	if len(wiki.Query.Search) > 0 {
		return wiki.Query.Search[0].Title
	}

	return ""
}
