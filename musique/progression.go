package musique

import (
	"encoding/json"
	"os"
)

type Progression struct {
	PageToken string
	Termine   bool
}

func ChargerProgression() (map[int]Progression, error) {
	progression := make(map[int]Progression)
	donnees, err := os.ReadFile("data/progression.json")
	if err != nil {
		if os.IsNotExist(err) {
			return progression, nil
		}
		return nil, err
	}
	err = json.Unmarshal(donnees, &progression)
	if err != nil {
		return nil, err
	}
	return progression, nil
}

func SauvegarderProgression(progression map[int]Progression) error {
	donnees, err := json.MarshalIndent(progression, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile("data/progression.json", donnees, 0644)
}
