
package main
 
import (
	"fmt"
	"os"
	"strings"
)
 
func main() {
	// On attend exactement un argument (le texte à afficher).
	if len(os.Args) != 2 {
		fmt.Println("Error: invalid number of arguments")
		fmt.Println("Usage: go run . \"Hello\"")
		os.Exit(1)
	}
 
	input := os.Args[1]
 
	// On convertit le \n littéral (deux caractères : \ et n)
	// en vrai saut de ligne, avant tout traitement.
	input = strings.ReplaceAll(input, "\\n", "\n")
 
	// On vérifie que chaque caractère est dans la plage ASCII imprimable
	// (32 à 126), ou un vrai saut de ligne.
	for _, char := range input {
		if (char < 32 || char > 126) && char != '\n' {
			fmt.Println("Error: invalid character in input")
			fmt.Println("Usage: go run . \"Hello\"")
			os.Exit(1)
		}
	}
 
	// On charge le fichier bannière standard.
	banner, err := loadBanner("fonts/standard.txt")
	if err != nil {
		fmt.Println("Error: could not load banner file:", err)
		os.Exit(1)
	}
 
	// On découpe l'entrée sur les vrais sauts de ligne.
	// Chaque élément de la slice est une ligne à afficher.
	segments := strings.Split(input, "\n")
 
	for i, segment := range segments {
		if segment != "" {
			printASCII(segment, banner)
		}
		// On ajoute une ligne vide entre les segments,
		// sauf après le dernier.
		if i < len(segments)-1 {
			fmt.Println()
		}
	}
}
 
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
			// index de début du caractère dans la bannière :
			// le premier caractère est l'espace (ASCII 32), donc on soustrait 32.
			// Chaque caractère occupe 9 lignes, et la première est une ligne vide,
			// donc on ajoute 1 pour pointer directement sur la première ligne utile.
			index := (int(ch)-32)*9 + 1
			if index+row < len(banner) {
				fmt.Print(banner[index+row])
			}
		}
		fmt.Println()
	}
}
