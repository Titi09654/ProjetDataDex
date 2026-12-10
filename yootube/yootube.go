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
	Info []YootubeReponse `json:"items"`
}

func MusicYoo(Nom string) []artists.Music {

	Rech := RechercheChaineArtiste(Nom)
	if Rech == "" {
		fmt.Println("Nous avons rencontrer un problème désolé")
		return nil
	}
	var yootb InformationYootube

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
	if apiKey == "" {
		fmt.Println("la clé yootube est introuvable")
		return nil
	}

	requeteURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/search?part=snippet&type=video&channelId=%s&key=%s&maxResults=50", Rech, apiKey)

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
	var Musique []artists.Music
	for _, YootubeReponse := range yootb.Info {
		nouvelleMusique := artists.Music{
			Titre:           YootubeReponse.Snippet.Title,
			VideoID:         YootubeReponse.Id.VideoID,
			DateSortieMusic: YootubeReponse.Snippet.DateSortieMusic,
		}
		Musique = append(Musique, nouvelleMusique)
	}
	var Stats InformationStats
	var ids string
	var videoIDs []string

	for _, musique := range Musique {
		videoIDs = append(videoIDs, musique.VideoID)
	}
	ids = strings.Join(videoIDs, ",")
	requetesURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/videos?part=statistics&id=%s&key=%s", ids, apiKey)
	reqStats, err := http.NewRequest("GET", requetesURL, nil)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	respStats, err := http.DefaultClient.Do(reqStats)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer respStats.Body.Close()

	if respStats.StatusCode != http.StatusOK {
		fmt.Println(respStats.Status)
		return nil
	}
	bodyStats, err := io.ReadAll(respStats.Body)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	err = json.Unmarshal(bodyStats, &Stats)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	for _, stat := range Stats.Info {
		for i := range Musique {

			if Musique[i].VideoID == stat.ID {
				nombreVues, err := strconv.ParseUint(stat.Statistics.NombreVues, 10, 64)

				if err != nil {
					fmt.Println(err)
					continue
				}

				Musique[i].NombreVues = uint(nombreVues)
				break
			}

		}
	}
	return Musique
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
