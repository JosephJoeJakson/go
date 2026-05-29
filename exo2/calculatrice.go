package main

import "fmt"

// Opération : op entre a et b
func operer(a, b float64, op string) (float64, error) {
	switch op {
	case "-":
		return a - b, nil
	case "+":
		return a + b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("division par zéro")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("opération inconnue : %s", op)
	}
}

// Retourne une closure pour l'opération demandée
func creerOperation(op string) func(float64, float64) float64 {
	switch op {
	case "-":
		return func(a, b float64) float64 { return a - b }
	case "+":
		return func(a, b float64) float64 { return a + b }
	case "*":
		return func(a, b float64) float64 { return a * b }
	case "/":
		return func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		}
	default:
		return func(a, b float64) float64 { return 0 }
	}
}

func main() {
	for {
		var a, b float64
		var op string

		fmt.Print("Entrez : n1 n2 op :")
		fmt.Scan(&a, &b, &op)

		// Break si l'opération est 'quit'
		if op == "quit" {
			break
		}

		resultat, err := operer(a, b, op)
		if err != nil {
			fmt.Println("Erreur :", err)
			continue
		}
		fmt.Printf("Résultat : %g\n", resultat)
	}
}
