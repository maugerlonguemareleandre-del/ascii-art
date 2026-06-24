package main

import (
	"fmt"
	"os"
	"strings"
	"color/color"
)

// loadBanner lit le fichier bannière et retourne ses lignes sous forme de slice.
// Chaque caractère ASCII imprimable occupe 8 lignes + 1 ligne vide = 9 lignes.
func loadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// printASCII affiche une ligne de texte en ASCII art.
// Pour chaque ligne de hauteur (0 à 7), on parcourt tous les caractères
// et on affiche la ligne correspondante dans la bannière.
func printASCII(text string, banner []string) {
	for row := 0; row < 8; row++ {
		for _, ch := range text {
			// Index de début du caractère dans la bannière :
			// le premier caractère est l'espace (ASCII 32), donc on soustrait 32.
			// Chaque caractère occupe 9 lignes (8 utiles + 1 vide de séparation).
			// On ajoute 1 pour sauter la ligne vide initiale du fichier.
			index := (int(ch)-32)*9 + 1
			if index+row < len(banner) {
				fmt.Print(banner[index+row])
			}
		}
		fmt.Println()
	}
}

// printASCIIColor affiche une ligne de texte en ASCII art avec couleur.
// Si colorSubstring est vide, toute la string est colorée.
// Sinon, seules les occurrences de colorSubstring sont colorées.
func printASCIIColor(text string, colorSubstring string, colorCode string, banner []string) {
	// Si pas de couleur, on utilise printASCII normal
	if colorCode == "" {
		printASCII(text, banner)
		return
	}

	// On construit le tableau de booléens :
	// isColored[i] = true si le caractère à la position i doit être coloré
	isColored := make([]bool, len(text))

	if colorSubstring == "" {
		// Pas de substring : on colore tout
		for i := range isColored {
			isColored[i] = true
		}
	} else {
		// On cherche chaque occurrence de colorSubstring dans text
		subLen := len(colorSubstring)
		for i := 0; i <= len(text)-subLen; i++ {
			if text[i:i+subLen] == colorSubstring {
				// On marque chaque caractère de l'occurrence
				for j := 0; j < subLen; j++ {
					isColored[i+j] = true
				}
			}
		}
	}

	// On affiche comme printASCII mais avec la couleur
	for row := 0; row < 8; row++ {
		for i, ch := range text {
			index := (int(ch)-32)*9 + 1
			// Si ce caractère est à colorer, on active la couleur
			if isColored[i] {
				fmt.Print(colorCode)
			}
			if index+row < len(banner) {
				fmt.Print(banner[index+row])
			}
			// On remet la couleur par défaut après chaque caractère coloré
			if isColored[i] {
				fmt.Print("\033[0m")
			}
		}
		fmt.Println()
	}
}

func main() {
	// On vérifie qu'on a au moins un argument (le texte à afficher).
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
		os.Exit(1)
	}

	var colorCode string      // le code ANSI de la couleur choisie
	var colorSubstring string // la substring à colorer (vide = toute la string)
	var input string          // le texte à afficher
	var bannerFile string     // le fichier bannière à utiliser

	// On regarde le premier argument : est-ce un flag --color= ?
	parts := strings.Split(os.Args[1], "=")

	if parts[0] == "--color" {
		// Le flag est présent
		if len(parts) != 2 || parts[1] == "" {
			fmt.Println("Usage: go run . [OPTION] [STRING]")
			fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
			os.Exit(1)
		}

		// On récupère la couleur
		colorCode = color.GetColor(parts[1])
		if colorCode == "" {
			fmt.Println("Error: unknown color:", parts[1])
			os.Exit(1)
		}

		// Après --color=<color>, on attend :
		// 2 args : --color=<color> "string"
		// 3 args : --color=<color> "string" banner
		// 3 args : --color=<color> substring "string"
		// 4 args : --color=<color> substring "string" banner
		if len(os.Args) == 3 {
			input = os.Args[2]
			colorSubstring = ""
			bannerFile = "standard"
		} else if len(os.Args) == 4 {
			// Est-ce que le dernier argument est un banner connu ?
			if isBanner(os.Args[3]) {
				input = os.Args[2]
				colorSubstring = ""
				bannerFile = os.Args[3]
			} else {
				colorSubstring = os.Args[2]
				input = os.Args[3]
				bannerFile = "standard"
			}
		} else if len(os.Args) == 5 {
			colorSubstring = os.Args[2]
			input = os.Args[3]
			bannerFile = os.Args[4]
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING]")
			fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
			os.Exit(1)
		}

	} else if len(parts) == 1 {
		// Pas de flag : comportement original
		if len(os.Args) == 2 {
			input = os.Args[1]
			bannerFile = "standard"
		} else if len(os.Args) == 3 && isBanner(os.Args[2]) {
			input = os.Args[1]
			bannerFile = os.Args[2]
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING]")
			fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
			os.Exit(1)
		}

	} else {
		// Flag inconnu
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
		os.Exit(1)
	}

	// On convertit le \n littéral en vrai saut de ligne.
	input = strings.ReplaceAll(input, "\\n", "\n")

	// On vérifie que chaque caractère est dans la plage ASCII imprimable.
	for _, char := range input {
		if (char < 32 || char > 126) && char != '\n' {
			fmt.Println("Error: invalid character in input")
			os.Exit(1)
		}
	}

	// On charge la bannière.
	banner, err := loadBanner("fonts/" + bannerFile + ".txt")
	if err != nil {
		fmt.Println("Error: could not load banner file:", err)
		os.Exit(1)
	}

	// On découpe sur les vrais sauts de ligne.
	segments := strings.Split(input, "\n")

	// On retire le dernier segment vide si besoin.
	if len(segments) > 0 && segments[len(segments)-1] == "" {
		segments = segments[:len(segments)-1]
	}

	for _, segment := range segments {
		if segment != "" {
			printASCIIColor(segment, colorSubstring, colorCode, banner)
		} else {
			fmt.Println()
		}
	}
}

// isBanner vérifie si le nom donné est un banner connu.
func isBanner(name string) bool {
	return name == "standard" || name == "shadow" || name == "thinkertoy"
}
