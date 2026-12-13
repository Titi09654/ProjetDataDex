package pagination

import "MusicDex/artists"

func PaginerArtistes(liste []artists.Artist, page int, limite int) ([]artists.Artist, int, int) {
	totalArtistes := len(liste)
	totalPages := (totalArtistes + limite - 1) / limite
	if page < 1 {
		page = 1
	}
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}
	debut := (page - 1) * limite
	fin := debut + limite

	if fin > totalArtistes {
		fin = totalArtistes
	}
	artistesPage := liste[debut:fin]
	return artistesPage, totalPages, page
}
