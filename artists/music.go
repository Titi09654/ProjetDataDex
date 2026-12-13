package artists

import "time"

type Music struct {
	Titre           string
	VideoID         string
	NombreVues      uint
	DateSortieMusic time.Time
	ArtistID        int
}
