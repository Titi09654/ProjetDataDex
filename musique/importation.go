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
		etat := progression[artiste.ID]
		if etat.Termine {
			fmt.Println("Déjà importé :", artiste.Nom)
			continue
		}
		fmt.Println("Importation de :", artiste.Nom)

		nouvellesMusiques, nouveauToken, err := yootube.MusicYoo(
			artiste.Nom,
			etat.PageToken,
			artiste.ID,
		)
		if err != nil {
			fmt.Println("Erreur pour", artiste.Nom, ":", err)
			return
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
		progression[artiste.ID] = Progression{
			PageToken: nouveauToken,
			Termine:   nouveauToken == "",
		}
		if err := SauvegarderMusiques(liste); err != nil {
			fmt.Println("Erreur de sauvegarde :", err)
			return
		}
		if err := SauvegarderProgression(progression); err != nil {
			fmt.Println("Erreur de sauvegarde de la progression :", err)
			return
		}
	}
	fmt.Println("Importation terminée !")
}
