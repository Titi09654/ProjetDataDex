package favoris

import (
	"encoding/json"
	"os"
)

const fichier = "favoris/data_favoris.json"

func ChargerFavoris() ([]int, error) {
	contenu, err := os.ReadFile(fichier)
	if err != nil {
		return nil, err
	}
	var favoris []int
	err = json.Unmarshal(contenu, &favoris)
	if err != nil {
		return nil, err
	}
	return favoris, nil
}

func AjouterFavori(id int) error {
	favoris, err := ChargerFavoris()
	if err != nil {
		return err
	}
	for _, favori := range favoris {
		if favori == id {
			return nil
		}
	}
	favoris = append(favoris, id)
	contenu, err := json.MarshalIndent(favoris, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(fichier, contenu, 0644)
}

func SupprimerFavori(id int) error {
	favoris, err := ChargerFavoris()
	if err != nil {
		return err
	}
	var nouveauxFavoris []int

	for _, favori := range favoris {
		if favori != id {
			nouveauxFavoris = append(nouveauxFavoris, favori)
		}
	}
	contenu, err := json.MarshalIndent(nouveauxFavoris, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(fichier, contenu, 0644)
}
