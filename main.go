package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"github.com/skip2/go-qrcode" 
)

type employer struct {
	fullname string
	ID       string
	dep      string
}

var database []employer
func genererBadge(e employer) {
	filename := fmt.Sprintf("%scarte d'employer", e.fullname)
	
	
	err := qrcode.WriteFile(e.ID, qrcode.Medium, 256, filename)
	
	if err != nil {
		fmt.Printf("Erreur lors de la création du QR pour %s\n", e.fullname)
	} else {
		fmt.Printf("-> Badge généré : %s\n", filename)
	}
}

func ajouterEmployer() {
	var e employer
	fmt.Print("Nom de l'employé : ")
	fmt.Scanln(&e.fullname)
	fmt.Print("Département : ")
	fmt.Scanln(&e.dep)

	num := rand.Uint32N(10000)
	e.ID = fmt.Sprintf("%s-%05d", e.dep, num)
	
	database = append(database, e)
	fmt.Println("--- Employé ajouté avec succès ! ---")
	genererBadge(e)
}

func afficherDatabase() {
	if len(database) == 0 {
		fmt.Println("\nLa base de données est vide.")
		return
	}
	fmt.Println("\n--- Liste des Employés ---")
	for i, emp := range database {
		fmt.Printf("%d. Nom: %-15s | ID: %-12s | Dept: %s\n", i+1, emp.fullname, emp.ID, emp.dep)
	}
}

func main() {
	for {
		fmt.Println("\n--- MENU GESTION ---")
		fmt.Println("1. Ajouter un employé")
		fmt.Println("2. Afficher la base de données")
		fmt.Println("0. Quitter")
		fmt.Print("Choisissez une option : ")

		var choice int
		_, err := fmt.Scanln(&choice)
		if err != nil {
			fmt.Println("Veuillez entrer un nombre valide.")
			continue
		}

		switch choice {
		case 1:
			ajouterEmployer()
		case 2:
			afficherDatabase()
		case 3:
			fmt.Println("Au revoir!")
			os.Exit(0)
		default:
			fmt.Println("Option invalide, réessayez.")
		}
	}
}