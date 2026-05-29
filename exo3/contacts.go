package main

import "fmt"

// Personne
type Personne struct {
	Prenom string
	Nom    string
	Age    int
	Email  string
}

// Retourne "Prenom Nom"
func (p Personne) NomComplet() string {
	return p.Prenom + " " + p.Nom
}

// Retourne une phrase de présentation
func (p Personne) Presentation() string {
	return fmt.Sprintf("%s, %d ans (%s)", p.NomComplet(), p.Age, p.Email)
}

// Adresse
type Adresse struct {
	Rue        string
	Ville      string
	CodePostal string
}

// Met l'adresse en une ligne
func (a Adresse) Format() string {
	return fmt.Sprintf("%s, %s %s", a.Rue, a.CodePostal, a.Ville)
}

// Employe 
type Employe struct {
	Personne 
	Adresse 
	Poste    string
	Salaire  float64
}

// Affiche toutes les infos de l'employé
func (e Employe) FicheEmploye() string {
	return fmt.Sprintf(
		"employé\n%s\nPoste : %s\nSalaire : %.2f €\nAdresse : %s",
		e.Presentation(), e.Poste, e.Salaire, e.Format())
}

// Modifie le salaire 
func (e *Employe) AugmenterSalaire(pct float64) {
	e.Salaire = e.Salaire + e.Salaire*pct/100
}

// Etudiant
type Etudiant struct {
	Personne
	Promo   string
	Moyenne float64
}

// Retourne TB / B / AB / P selon la moyenne
func (et Etudiant) MentionObtenue() string {
	switch {
	case et.Moyenne >= 16:
		return "Très Bien"
	case et.Moyenne >= 14:
		return "Bien"
	case et.Moyenne >= 12:
		return "Assez Bien"
	case et.Moyenne >= 10:
		return "Passable"
	default:
		return "Ajourné"
	}
}

// Affiche toutes les infos de l'étudiant
func (et Etudiant) FicheEtudiant() string {
	return fmt.Sprintf(
		"etudiant\n%s\nPromo : %s\nMoyenne : %.2f → %s",
		et.Presentation(), et.Promo, et.Moyenne, et.MentionObtenue())
}

func main() {
	// 2 employes
	emp1 := Employe{
		Personne: Personne{Prenom: "Joe", Nom: "Josef", Age: 35, Email: "joe@test.fr"},
		Adresse:  Adresse{Rue: "12 rue des Lilas", Ville: "Paris", CodePostal: "75001"},
		Poste:    "Développeur",
		Salaire:  42000,
	}

	emp2 := Employe{
		Personne: Personne{Prenom: "Tom", Nom: "Josef", Age: 48, Email: "tom@test.fr"},
		Adresse:  Adresse{Rue: "5 avenue Victor Hugo", Ville: "Lyon", CodePostal: "69002"},
		Poste:    "Chef de projet",
		Salaire:  85000,
	}


	emp1.AugmenterSalaire(10)

	// 2 étudiants
	etu1 := Etudiant{
		Personne: Personne{Prenom: "Jean", Nom: "Petit", Age: 21, Email: "jean@esgi.fr"},
		Promo:    "M2 2025-2026",
		Moyenne:  17.5,
	}

	etu2 := Etudiant{
		Personne: Personne{Prenom: "David", Nom: "Joe", Age: 27, Email: "david@esgi.fr"},
		Promo:    "M2 2025-2026",
		Moyenne:  10.2,
	}

	// Affichage 
	fmt.Println(emp1.FicheEmploye())
	fmt.Println()
	fmt.Println(emp2.FicheEmploye())
	fmt.Println()
	fmt.Println(etu1.FicheEtudiant())
	fmt.Println()
	fmt.Println(etu2.FicheEtudiant())
}
