package filtres

import (
	"MusicDex/artists"
	"strings"
)

type Filtres struct {
	MotCle  string
	Annees  []int
	MinVues uint
}

func FiltreMusic(liste []artists.Music, filtres Filtres) []artists.Music {

	var resultat []artists.Music

	for _, m := range liste {
		anneeTrouver := false
		for _, i := range filtres.Annees {
			if i == m.DateSortieMusic.Year() {
				anneeTrouver = true
			}
		}
		if len(filtres.Annees) > 0 && !anneeTrouver {
			continue
		}
		if m.NombreVues < filtres.MinVues && filtres.MinVues > 0 {
			continue
		}

		if filtres.MotCle != "" && !strings.Contains(m.Titre, filtres.MotCle) {
			continue
		}
		resultat = append(resultat, m)
	}
	return resultat
}

func FiltreArtistes(liste []artists.Artist, nom string, genres []string, nationalites []string) []artists.Artist {
	var resultat []artists.Artist

	for _, artist := range liste {
		if nom != "" && !strings.Contains(strings.ToLower(artist.Nom), strings.ToLower(nom)) {
			continue
		}
		genreTrouver := false
		for _, genre := range genres {
			if genre == artist.Genre {
				genreTrouver = true
				break
			}
		}
		if len(genres) > 0 && !genreTrouver {
			continue
		}
		nationaliteTrouver := false
		for _, nationalite := range nationalites {
			if nationalite == artist.Nationnalite {
				nationaliteTrouver = true
				break
			}
		}
		if len(nationalites) > 0 && !nationaliteTrouver {
			continue
		}
		resultat = append(resultat, artist)
	}
	return resultat
}
