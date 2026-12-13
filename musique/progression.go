package musique

import (
	"encoding/json"
	"os"
)

func ChargerProgression() (map[int]string, error) {
	progression := make(map[int]string)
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

func SauvegarderProgression(progression map[int]string) error {
	donnees, err := json.MarshalIndent(progression, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile("data/progression.json", donnees, 0644)
}
