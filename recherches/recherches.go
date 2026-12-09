package recherches

import (
	"MusicDex/artists"
	"MusicDex/yootube"
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func RechercheArtist(Nom string) []artists.Artist {

	var resultats []artists.Artist
	for _, artist := range artists.AllArtists {
		if strings.Contains(strings.ToLower(Nom), strings.ToLower(artist.Nom)) || strings.Contains(strings.ToLower(artist.Nom), strings.ToLower(Nom)) {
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
	resultatsArtistes := RechercheArtist(recherche)
	resultatsMusiques := RechercheMusique(recherche, "")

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
func RechercheMusique(titre string, nomArtiste string) []artists.Music {
	var yootb yootube.InformationYootube
	recherche := titre + " " + nomArtiste
	recherche = url.QueryEscape(recherche)

	rep, err := os.Open("Api_clé.env")
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rep.Close()

	lecture := bufio.NewScanner(rep)

	var apiKey string

	for lecture.Scan() {

		ligne := lecture.Text()
		parties := strings.Split(ligne, "=")
		if parties[0] == "YOUTUBE_API_KEY" {
			apiKey = strings.Trim(parties[1], "\"")
		}
	}
	err = lecture.Err()
	if err != nil {
		fmt.Println(err)
		return nil
	}

	requeteURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/search?part=snippet&type=video&q=%s&key=%s&maxResults=10", recherche, apiKey)
	req, err := http.NewRequest("GET", requeteURL, nil)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println(resp.Status)
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	err = json.Unmarshal(body, &yootb)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	var musiques []artists.Music

	for _, video := range yootb.Info {
		nouvelleMusique := artists.Music{
			Titre:   video.Snippet.Title,
			VideoID: video.Id.VideoID,
		}

		musiques = append(musiques, nouvelleMusique)

	}
	return musiques
}
