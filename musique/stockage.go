package musique

import (
	"MusicDex/artists"
	"encoding/json"
	"os"
)

func ChargerMusiques() ([]artists.Music, error) {
	fichier, err := os.ReadFile("data/musique.json")
	if err != nil {
		return nil, err
	}
	var liste []artists.Music

	err = json.Unmarshal(fichier, &liste)
	if err != nil {
		return nil, err
	}
	return liste, nil
}
func SauvegarderMusiques(liste []artists.Music) error {
	donnees, err := json.MarshalIndent(liste, "", "    ")
	if err != nil {
		return err
	}
	err = os.WriteFile("data/musique.json", donnees, 0644)
	if err != nil {
		return err
	}
	return nil
}
