package main

import "fmt"

const Nom = "Adrien"
const (
	IMCMaigreur = 18.5
	IMCNormal   = 25.0
	IMCSurpoids = 30.0
)

func main() {
	// Poids en KG et taille en M
	var poids float64 = 70.5
	var taille float64 = 1.75

	// Calcul de l'IMC
	imc := poids / (taille * taille)

	fmt.Printf("%s, votre IMC est : %.2f\n", Nom, imc)

	if imc < IMCMaigreur {
		fmt.Println("Catégorie : Maigreur")
	} else if imc < IMCNormal {
		fmt.Println("Catégorie : Normal")
	} else if imc < IMCSurpoids {
		fmt.Println("Catégorie : Surpoids")
	} else {
		fmt.Println("Catégorie : Obésité")
	}
}
