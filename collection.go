package artists

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

var UserArtists = []Artist{}
var AllArtists []Artist

func LoadArtists() error {

	lec, err := os.ReadFile("data/artists.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			AllArtists = []Artist{}
			AllArtists = append(AllArtists, Artists...)
			return nil
		}
		return err
	}
	err = json.Unmarshal(lec, &UserArtists)
	if err != nil {
		return err
	}
	AllArtists = []Artist{}
	AllArtists = append(AllArtists, Artists...)
	AllArtists = append(AllArtists, UserArtists...)
	return nil
}

func SaveArtists() error {

	result, err := json.Marshal(UserArtists)
	if err != nil {
		return err
	}
	err = os.WriteFile("data/artists.json", result, 0644)
	if err != nil {
		return err
	}

	return nil
}

func RemoveArtist(ID int) error {

	for index, artist := range UserArtists {
		fmt.Println(artist)
		if ID == artist.ID {
			UserArtists = append(UserArtists[:index], UserArtists[index+1:]...)
			AllArtists = []Artist{}
			AllArtists = append(AllArtists, Artists...)
			AllArtists = append(AllArtists, UserArtists...)
			err := SaveArtists()
			if err != nil {
				return err
			}
			return nil
		}
	}
	return errors.New("Artiste introuvable")
}

func AddArtist(Nom string, Photo string) error {

	var GrandID int
	GrandID = 0
	for _, artist := range AllArtists {
		if artist.ID > GrandID {
			GrandID = artist.ID
		}
	}
	newArtist := Artist{ID: GrandID + 1, Nom: Nom, Photo: Photo}
	UserArtists = append(UserArtists, newArtist)
	AllArtists = []Artist{}
	AllArtists = append(AllArtists, Artists...)
	AllArtists = append(AllArtists, UserArtists...)

	err := SaveArtists()
	if err != nil {
		return err
	}
	return nil
}
