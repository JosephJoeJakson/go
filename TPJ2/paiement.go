package main

//KALUZNY Adrien M2 IW 2026

import (
	"fmt"
	"math"
)

type Payeur interface {
	Payer(montant float64) (string, error)
}

type CarteCredit struct {
	Numero    string
	Titulaire string
	Solde     float64
}

type PayPal struct {
	Email string
	Solde float64
}

type Crypto struct {
	Adresse string
	Solde   float64
	Monnaie string
}

func (cc *CarteCredit) Payer(montant float64) (string, error) {
	if montant > cc.Solde {
		return "", fmt.Errorf("solde insuffisant, manque %.2f", montant-cc.Solde)
	}
	cc.Solde -= montant
	quatreDerniers := cc.Numero[len(cc.Numero)-4:]
	return fmt.Sprintf("Transaction CB %s confirmer", quatreDerniers), nil
}

func (pp *PayPal) Payer(montant float64) (string, error) {
	if montant > pp.Solde {
		return "", fmt.Errorf("solde insuffisant, manque %.2f", montant-pp.Solde)
	}
	pp.Solde -= montant
	return fmt.Sprintf("Paiement PayPal de %.2f vers %s", montant, pp.Email), nil
}

func (c *Crypto) Payer(montant float64) (string, error) {
	if montant > c.Solde {
		return "", fmt.Errorf("solde insuffisant, manque %.2f", montant-c.Solde)
	}
	c.Solde -= montant
	btc := math.Round(montant/50000*1000) / 1000
	return fmt.Sprintf("Paiement de %.3f %s (%.2f) vers %s", btc, c.Monnaie, montant, c.Adresse), nil
}

func ProcesserPanier(payeur Payeur, articles []float64) {
	total := 0.0
	for _, prix := range articles {
		total += prix
	}
	fmt.Printf("Panier : %d articles — Total : %.2f\n", len(articles), total)

	switch v := payeur.(type) {
	case *CarteCredit:
		fmt.Println("Mode  : Carte Crédit -", v.Titulaire)
	case *PayPal:
		fmt.Println("Mode  : PayPal -", v.Email)
	case *Crypto:
		fmt.Println("Mode  : Crypto -", v.Monnaie)
	}

	recu, err := payeur.Payer(total)
	if err != nil {
		fmt.Println("Échec :", err)
		return
	}
	fmt.Println("OK    :", recu)
}

func main() {
	articles := []float64{19.99, 45.50, 12.00}

	carte := &CarteCredit{Numero: "4539148803436467", Titulaire: "Alice Martin", Solde: 200}
	paypal := &PayPal{Email: "test@example.xyz", Solde: 50}
	crypto := &Crypto{Adresse: "bc1qxy2k", Solde: 100000, Monnaie: "BTC"}

	ProcesserPanier(carte, articles)
	fmt.Println()
	ProcesserPanier(paypal, articles)
	fmt.Println()
	ProcesserPanier(crypto, articles)
}
