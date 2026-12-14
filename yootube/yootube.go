package yootube

import (
	"MusicDex/artists"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type YootubeReponse struct {
	Id         Id         `json:"id"`
	Snippet    Snippet    `json:"snippet"`
	Statistics Statistics `json:"statistics"`
}

type Statistics struct {
	NombreVues string `json:"viewCount"`
}
type VideoStats struct {
	ID         string     `json:"id"`
	Statistics Statistics `json:"statistics"`
}

type InformationStats struct {
	Info []VideoStats `json:"items"`
}

type Id struct {
	VideoID string `json:"videoId"`
}
type Snippet struct {
	Title           string    `json:"title"`
	DateSortieMusic time.Time `json:"publishedAt"`
}
type InformationYootube struct {
	Info          []YootubeReponse `json:"items"`
	NextPageToken string           `json:"nextPageToken"`
}

type ResourceID struct {
	VideoID string `json:"videoId"`
}

func MusicYoo(Nom string, pageToken string, ArtistID int) ([]artists.Music, string, error) {

	Rech := RechercheChaineArtiste(Nom)
	if Rech == "" {
		fmt.Println("Nous avons rencontré un problème, désolé")
		return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
	}

	var yootb InformationYootube

	rep, err := os.Open("Api_clé.env")
	if err != nil {
		fmt.Println(err)
		return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
	}
	defer rep.Close()

	lecture := bufio.NewScanner(rep)
	var apiKey string

	for lecture.Scan() {
		ligne := lecture.Text()
		parties := strings.Split(ligne, "=")

		if len(parties) > 1 && parties[0] == "YOUTUBE_API_KEY" {
			apiKey = strings.Trim(parties[1], "\"")
		}
	}
	err = lecture.Err()
	if err != nil {
		fmt.Println(err)
		return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
	}
	if apiKey == "" {
		fmt.Println("La clé YouTube est introuvable")
		return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
	}
	var Musique []artists.Music

	for i := 0; i < 2; i++ {

		requeteURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/search?part=snippet&type=video&channelId=%s&key=%s&maxResults=50&pageToken=%s", Rech, apiKey, pageToken)

		req, err := http.NewRequest("GET", requeteURL, nil)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
		}
		if resp.StatusCode != http.StatusOK {
			corps, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			fmt.Println("Erreur YouTube :", resp.Status)
			fmt.Println(string(corps))
			return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
		}
		err = json.Unmarshal(body, &yootb)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des musiques de %s", Nom)
		}
		for _, YootubeReponse := range yootb.Info {
			nouvelleMusique := artists.Music{
				Titre:           YootubeReponse.Snippet.Title,
				VideoID:         YootubeReponse.Id.VideoID,
				DateSortieMusic: YootubeReponse.Snippet.DateSortieMusic,
				ArtistID:        ArtistID,
			}
			Musique = append(Musique, nouvelleMusique)
		}
		pageToken = yootb.NextPageToken

		if pageToken == "" {
			break
		}
	}
	var Stats InformationStats
	var ids string
	var videoIDs []string

	for debut := 0; debut < len(Musique); debut += 50 {
		fin := debut + 50
		if fin > len(Musique) {
			fin = len(Musique)
		}
		videoIDs = nil

		for _, musique := range Musique[debut:fin] {
			videoIDs = append(videoIDs, musique.VideoID)
		}
		ids = strings.Join(videoIDs, ",")

		requetesURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/videos?part=statistics&id=%s&key=%s", ids, apiKey)

		reqStats, err := http.NewRequest("GET", requetesURL, nil)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des statistiques de %s", Nom)
		}
		respStats, err := http.DefaultClient.Do(reqStats)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des statistiques de %s", Nom)
		}
		if respStats.StatusCode != http.StatusOK {
			fmt.Println(respStats.Status)
			respStats.Body.Close()
			return nil, pageToken, fmt.Errorf("échec de récupération des statistiques de %s", Nom)
		}
		bodyStats, err := io.ReadAll(respStats.Body)
		respStats.Body.Close()

		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des statistiques de %s", Nom)
		}
		err = json.Unmarshal(bodyStats, &Stats)
		if err != nil {
			fmt.Println(err)
			return nil, pageToken, fmt.Errorf("échec de récupération des statistiques de %s", Nom)
		}
		for _, stat := range Stats.Info {
			for i := range Musique {
				if Musique[i].VideoID == stat.ID {
					nombreVues, err := strconv.ParseUint(
						stat.Statistics.NombreVues, 10, 64,
					)
					if err != nil {
						fmt.Println(err)
						continue
					}
					Musique[i].NombreVues = uint(nombreVues)
					break
				}
			}
		}
	}
	return Musique, pageToken, nil
}

func RechercheChaineArtiste(Nom string) string {

	type ChannelID struct {
		ChannelID string `json:"channelId"`
	}
	type ChannelSnippet struct {
		Title string `json:"title"`
	}
	type ChannelResponse struct {
		Id      ChannelID      `json:"id"`
		Snippet ChannelSnippet `json:"snippet"`
	}
	type ChannelList struct {
		Info []ChannelResponse `json:"items"`
	}
	var yootb ChannelList

	rep, err := os.Open("Api_clé.env")
	if err != nil {
		fmt.Println(err)
		return ""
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
		return ""
	}
	if apiKey == "" {
		fmt.Println("la clé yootube est introuvable")
		return ""
	}
	Name := url.QueryEscape(Nom)
	requeteURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/search?part=snippet&q=%s&type=channel&key=%s", Name, apiKey)

	req, err := http.NewRequest("GET", requeteURL, nil)
	if err != nil {
		fmt.Println(err)
		return ""
	}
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
	err = json.Unmarshal(body, &yootb)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if len(yootb.Info) == 0 {
		fmt.Println("Aucune chaîne trouvée")
		return ""
	}

	return yootb.Info[0].Id.ChannelID
}
