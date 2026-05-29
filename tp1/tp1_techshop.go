package main

import (
	"fmt"
	"strings"
)

// Produit 
type Produit struct {
	ID        int
	Nom       string
	Marque    string
	Prix      float64
	Stock     int
	Categorie string
	Actif     bool
}

// Catalogue 
type Catalogue struct {
	produits []Produit
}


// Ajoute un produit
func (c *Catalogue) AjouterProduit(p Produit) error {
	for _, existant := range c.produits {
		if existant.ID == p.ID {
			return fmt.Errorf("ID %d dupliqué", p.ID)
		}
	}
	c.produits = append(c.produits, p)
	return nil
}

// Retourne le produit ayant cet ID ou une erreur
func (c Catalogue) TrouverParID(id int) (Produit, error) {
	for _, p := range c.produits {
		if p.ID == id {
			return p, nil
		}
	}
	return Produit{}, fmt.Errorf("aucun produit avec l'ID %d", id)
}

// Retourne tous les produits d'une catégorie
func (c Catalogue) TrouverParCategorie(cat string) []Produit {
	resultat := []Produit{}
	for _, p := range c.produits {
		if strings.EqualFold(p.Categorie, cat) {
			resultat = append(resultat, p)
		}
	}
	return resultat
}

// Baisse le prix de tous les produits d'une catégorie
func (c *Catalogue) AppliquerReduction(categorie string, pct float64) int {
	nb := 0
	for i := range c.produits {
		if strings.EqualFold(c.produits[i].Categorie, categorie) {
			c.produits[i].Prix = c.produits[i].Prix - c.produits[i].Prix*pct/100
			nb++
		}
	}
	return nb
}

// Réduit le stock et erreur si le stock est insuffisant
func (c *Catalogue) Vendre(id int, qte int) error {
	for i := range c.produits {
		if c.produits[i].ID == id {
			if c.produits[i].Stock < qte {
				return fmt.Errorf("stock insuffisant : %d en stock, %d demandés",
					c.produits[i].Stock, qte)
			}
			c.produits[i].Stock = c.produits[i].Stock - qte
			return nil
		}
	}
	return fmt.Errorf("aucun produit avec l'ID %d", id)
}

// Retourne un résumé nb de produits et valeur totale du stock
func (c Catalogue) Rapport() string {
	valeurTotale := 0.0
	for _, p := range c.produits {
		valeurTotale = valeurTotale + p.Prix*float64(p.Stock)
	}
	return fmt.Sprintf("Catalogue : %d produits, valeur totale du stock : %.2f ",
		len(c.produits), valeurTotale)
}

// Affiche un produit sur une ligne lisible
func afficherProduit(p Produit) {
	etat := "actif"
	if !p.Actif {
		etat = "inactif"
	}
	fmt.Printf("  [%d] %s %s - %.2f € - stock: %d - %s (%s)\n",
		p.ID, p.Marque, p.Nom, p.Prix, p.Stock, p.Categorie, etat)
}

func main() {
	// 5 produits
	cat := Catalogue{produits: []Produit{
		{ID: 1, Nom: "iPhone 15", Marque: "Apple", Prix: 999.0, Stock: 10, Categorie: "Smartphone", Actif: true},
		{ID: 2, Nom: "MacBook Air", Marque: "Apple", Prix: 1299.0, Stock: 5, Categorie: "Ordinateur", Actif: true},
		{ID: 3, Nom: "Galaxy S24", Marque: "Samsung", Prix: 849.0, Stock: 8, Categorie: "Smartphone", Actif: true},
		{ID: 4, Nom: "ThinkPad X1", Marque: "Lenovo", Prix: 1599.0, Stock: 3, Categorie: "Ordinateur", Actif: true},
		{ID: 5, Nom: "AirPods Pro", Marque: "Apple", Prix: 279.0, Stock: 20, Categorie: "Audio", Actif: true},
	}}

	// Menu CLI interactif (boucle for = while true)
	for {
		fmt.Println("[1] Ajouter  [2] Chercher  [3] Soldes  [4] Vendre  [5] Rapport  [0] Quitter")
		fmt.Print("Votre choix : ")

		var choix int
		fmt.Scan(&choix)

		switch choix {
		case 1: // Ajouter
			var p Produit
			fmt.Print("ID : ")
			fmt.Scan(&p.ID)
			fmt.Print("Nom : ")
			fmt.Scan(&p.Nom)
			fmt.Print("Marque : ")
			fmt.Scan(&p.Marque)
			fmt.Print("Prix : ")
			fmt.Scan(&p.Prix)
			fmt.Print("Stock : ")
			fmt.Scan(&p.Stock)
			fmt.Print("Categorie : ")
			fmt.Scan(&p.Categorie)
			p.Actif = true

			if err := cat.AjouterProduit(p); err != nil {
				fmt.Println("Erreur :", err)
			} else {
				fmt.Println("Produit ajouté")
			}

		case 2: // Chercher par catégorie
			fmt.Print("Catégorie à chercher : ")
			var c string
			fmt.Scan(&c)
			trouves := cat.TrouverParCategorie(c)
			if len(trouves) == 0 {
				fmt.Println("Aucun produit")
			} else {
				fmt.Printf("%d produit trouvé :\n", len(trouves))
				for _, p := range trouves {
					afficherProduit(p)
				}
			}

		case 3: // Réduction sur une catégorie
			fmt.Print("Catégorie en solde : ")
			var c string
			fmt.Scan(&c)
			fmt.Print("Pourcentage de réduction : ")
			var pct float64
			fmt.Scan(&pct)
			nb := cat.AppliquerReduction(c, pct)
			fmt.Printf("%d produit en promotion (-%.0f%%).\n", nb, pct)

		case 4: // Vendre
			fmt.Print("ID du produit : ")
			var id, qte int
			fmt.Scan(&id)
			fmt.Print("Quantité : ")
			fmt.Scan(&qte)
			if err := cat.Vendre(id, qte); err != nil {
				fmt.Println("Erreur :", err)
			} else {
				fmt.Println("Vente effectuée")
			}

		case 5: // Rapport
			fmt.Println(cat.Rapport())

		case 0: // Quitter
			return

		default:
			fmt.Println("Invalide")
		}
	}
}
