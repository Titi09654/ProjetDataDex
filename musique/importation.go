package musique

import (
	"MusicDex/artists"
	yootube "MusicDex/yootube"
	"fmt"
)

func ImporterToutesLesMusiques() {
	progression, err := ChargerProgression()
	if err != nil {
		fmt.Println("Erreur de chargement de la progression :", err)
		return
	}
	liste, err := ChargerMusiques()
	if err != nil {
		fmt.Println("Erreur de chargement :", err)
		return
	}
	for _, artiste := range artists.AllArtists {
		fmt.Println("Importation de :", artiste.Nom)

		token := progression[artiste.ID]
		nouvellesMusiques, nouveauToken := yootube.MusicYoo(artiste.Nom, token, artiste.ID)
		if nouveauToken != "" {
			progression[artiste.ID] = nouveauToken
		}
		for _, nouvelle := range nouvellesMusiques {
			existe := false
			for _, ancienne := range liste {
				if ancienne.ArtistID == nouvelle.ArtistID &&
					ancienne.VideoID == nouvelle.VideoID {
					existe = true
					break
				}
			}
			if !existe {
				liste = append(liste, nouvelle)
			}
		}
	}
	err = SauvegarderMusiques(liste)
	if err != nil {
		fmt.Println("Erreur de sauvegarde :", err)
		return
	}
	err = SauvegarderProgression(progression)
	if err != nil {
		fmt.Println("Erreur de sauvegarde de la progression :", err)
		return
	}
	fmt.Println("Importation terminée !")
}
