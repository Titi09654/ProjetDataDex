package artists

var AllArtists []Artist

func LoadArtists() error {
	AllArtists = []Artist{}
	AllArtists = append(AllArtists, Artists...)
	return nil
}
