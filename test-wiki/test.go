package main

import (
	"MusicDex/artists"
	"MusicDex/recherches"
	"fmt"
)

func main() {

	err := artists.LoadArtists()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(artists.AllArtists)
	resultats := recherches.RechercheArtist("inconnu")

	if len(resultats) == 0 {
		fmt.Println("Aucun artiste trouvé")
		return
	}

	for _, artist := range resultats {
		fmt.Println("Artiste trouvé :", artist.Nom)
	}
}
