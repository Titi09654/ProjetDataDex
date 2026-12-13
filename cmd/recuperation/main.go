package main

import (
	"fmt"

	"MusicDex/artists"
	"MusicDex/musique"
)

func main() {
	artists.LoadArtists()
	fmt.Println("Début de l'importation...")

	musique.ImporterToutesLesMusiques()
	fmt.Println("Fin de l'importation.")
}
