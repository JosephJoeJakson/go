package main

import "fmt"

const (
	Aucun  = iota // 0
	Bronze        // 1
	Argent        // 2
	Or            // 3
)

// recompensesPour construit la liste des récompenses d'un joueur selon son niveau
func recompensesPour(niveau int) []string {
	// slice avec make : longueur 0, capacité 3 
	butin := make([]string, 0, 3)

	switch niveau {
	case Or:
		butin = append(butin, "bouclier")
		fallthrough
	case Argent:
		butin = append(butin, "épée")
		fallthrough
	case Bronze:
		butin = append(butin, "potion")
	default:
		// rien 
	}

	return butin
}

func main() {
	// slice des niveaux pour 4 joueurs
	niveaux := []int{Bronze, Argent, Or, Aucun}

	// boucle for range sur les niveaux
	for i, niveau := range niveaux {
		butin := recompensesPour(niveau)

		fmt.Printf("Joueur %d niveau %d gagne %d objet (cap %d) :\n",
			i+1, niveau, len(butin), cap(butin))

		if len(butin) == 0 {
			fmt.Println("  - rien")
		}

		// boucle for range sur le slice de butin
		for _, objet := range butin {
			fmt.Println("  -", objet)
		}

		fmt.Println()
	}
}
