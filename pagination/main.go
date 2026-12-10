package main

import "fmt"

type Morceau struct {
	Titre string

	Artiste string

	Genre string

	Style string

	Pays string

	Annee int

	Vues int
}

func paginer(liste []Morceau, page int, parPage int) ([]Morceau, int) {

	if page < 1 {

		page = 1

	}

	if parPage < 1 {

		parPage = 10

	}

	nbPages := len(liste) / parPage

	if len(liste)%parPage != 0 {

		nbPages++

	}

	debut := (page - 1) * parPage

	if debut >= len(liste) {

		return []Morceau{}, nbPages

	}

	fin := debut + parPage

	if fin > len(liste) {

		fin = len(liste)

	}

	return liste[debut:fin], nbPages

}

func main() {

	morceaux := []Morceau{

		{Titre: "Son 1", Pays: "FR", Vues: 1000},

		{Titre: "Son 2", Pays: "US", Vues: 2000},

		{Titre: "Son 3", Pays: "GB", Vues: 3000},
	}

	pageMusiques, nbPages := paginer(morceaux, 1, 2)

	fmt.Printf("Page 1 / %d\n", nbPages)

	for _, m := range pageMusiques {

		fmt.Printf("- %s | %s | %d vues\n", m.Titre, m.Pays, m.Vues)

	}

}
