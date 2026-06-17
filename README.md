# ascii-art

Projet réalisé à Zone 01 Normandie dans le cadre du cursus Go.

Programme qui reçoit une chaîne de caractères en argument et l'affiche en représentation graphique ASCII, en s'appuyant sur des fichiers bannières.

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
```

---

## Utilisation

```bash
go run . "Hello"
go run . "Hello There"
go run . "Hello\nThere"
go run . "Hello\n\nThere"
go run . "{Hello 123}"
```

En cas d'erreur (mauvais nombre d'arguments ou caractère invalide) :

```
Error: invalid number of arguments
Usage: go run . "Hello"
```

---

## Structure du projet

```
ascii-art/
├── fonts/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── main.go
├── go.mod
└── README.md
```

Les fichiers dans `fonts/` ne doivent pas être modifiés. Ils contiennent les représentations graphiques de tous les caractères ASCII imprimables.

---

## Ce que fait le programme, étape par étape

### 1. Vérification des arguments

```go
if len(os.Args) != 2 {
    fmt.Println("Error: invalid number of arguments")
    fmt.Println("Usage: go run . \"Hello\"")
    os.Exit(1)
}
```

`os.Args` est une slice qui contient tous les arguments passés au programme. `os.Args[0]` est toujours le nom du programme lui-même, `os.Args[1]` est le premier vrai argument. On vérifie donc que `len(os.Args) == 2` : le programme + exactement un argument.

Si ce n'est pas le cas, on affiche un message d'erreur et on quitte avec `os.Exit(1)`. Le code `1` indique une sortie en erreur (par convention, `0` = succès).

---

### 2. Conversion du \n littéral

```go
input = strings.ReplaceAll(input, "\\n", "\n")
```

Quand on tape `go run . "Hello\nThere"` dans le terminal, le shell passe la chaîne telle quelle au programme. Le `\n` est donc deux caractères : un backslash `\` et la lettre `n`. Ce n'est pas un vrai saut de ligne.

`strings.ReplaceAll` parcourt toute la string et remplace chaque occurrence de ce qu'on cherche (`"\\n"`, c'est-à-dire le littéral `\n`) par ce qu'on veut (`"\n"`, le vrai caractère de saut de ligne).

Cette conversion doit absolument se faire **avant** la validation et le découpage, sinon on travaillerait sur les mauvaises données.

---

### 3. Validation des caractères

```go
for _, char := range input {
    if (char < 32 || char > 126) && char != '\n' {
        fmt.Println("Error: invalid character in input")
        os.Exit(1)
    }
}
```

On parcourt chaque caractère de l'entrée. Les seuls caractères acceptés sont :
- Les caractères ASCII imprimables : valeur 32 (espace `' '`) à 126 (`'~'`)
- Le vrai saut de ligne `'\n'` (qu'on vient de créer avec le ReplaceAll)

Tout autre caractère (accents, emojis, caractères de contrôle...) déclenche une erreur. Le `&& char != '\n'` est important : il permet de ne pas rejeter les vrais sauts de ligne qu'on vient d'insérer.

---

### 4. Lecture du fichier bannière

```go
func loadBanner(path string) ([]string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    return strings.Split(string(data), "\n"), nil
}
```

`os.ReadFile` lit l'intégralité du fichier et le retourne sous forme de `[]byte`. On le convertit en string, puis `strings.Split` le découpe ligne par ligne. On obtient une slice où chaque élément est une ligne du fichier.

La fonction retourne deux valeurs : la slice et une erreur éventuelle. C'est le pattern standard en Go pour la gestion d'erreurs : on ne lève pas d'exception, on retourne explicitement l'erreur et on la gère à l'endroit où on appelle la fonction.

---

### 5. Format des fichiers bannières

Chaque fichier bannière contient la représentation graphique de tous les caractères ASCII imprimables, dans l'ordre, à partir de l'espace (ASCII 32) jusqu'à `~` (ASCII 126).

Chaque caractère est représenté sur **8 lignes de hauteur**, précédées d'**une ligne vide** de séparation. Chaque bloc occupe donc **9 lignes** dans le fichier.

```
(ligne vide)     ← séparateur
(8 lignes vides) ← représentation de l'espace ' '
(ligne vide)     ← séparateur
._..
|.|.
|.|.             ← représentation de '!'
...
```

---

### 6. Calcul de l'index d'un caractère dans la bannière

Pour retrouver où commence un caractère dans la slice :

```
index = (valeur ASCII du caractère - 32) * 9 + 1
```

- On soustrait 32 parce que le premier caractère du fichier est l'espace (ASCII 32).
- On multiplie par 9 parce que chaque caractère occupe 9 lignes (8 utiles + 1 vide de séparation).
- On ajoute 1 pour sauter la ligne vide qui précède chaque bloc et pointer directement sur la première ligne utile.

Exemple pour `A` (ASCII 65) :

```
(65 - 32) * 9 + 1 = 33 * 9 + 1 = 297 + 1 = 298
```

`A` commence à la ligne 298 de la slice. Les lignes 298 à 305 (8 lignes) contiennent sa représentation graphique.

---

### 7. Affichage

```go
func printASCII(text string, banner []string) {
    for row := 0; row < 8; row++ {
        for _, ch := range text {
            index := (int(ch)-32)*9 + 1
            if index+row < len(banner) {
                fmt.Print(banner[index+row])
            }
        }
        fmt.Println()
    }
}
```

On ne peut pas afficher les caractères un par un de gauche à droite : chaque caractère fait 8 lignes de haut, et on doit afficher tous les caractères sur la même ligne horizontale.

La logique est donc inversée :
- La boucle extérieure parcourt les 8 lignes de hauteur (`row` de 0 à 7).
- Pour chaque ligne de hauteur, la boucle intérieure parcourt tous les caractères du texte.
- Pour chaque caractère, on calcule son index dans la bannière et on affiche `banner[index + row]`, c'est-à-dire la ligne `row` de ce caractère.

À la fin de chaque ligne de hauteur, `fmt.Println()` fait un vrai retour à la ligne.

---

### 8. Gestion des segments et des \n

```go
segments := strings.Split(input, "\n")

if len(segments) > 0 && segments[len(segments)-1] == "" {
    segments = segments[:len(segments)-1]
}

for _, segment := range segments {
    if segment != "" {
        printASCII(segment, banner)
    } else {
        fmt.Println()
    }
}
```

`strings.Split` découpe l'entrée sur les vrais sauts de ligne. Chaque élément de la slice `segments` est une ligne à afficher indépendamment.

Un détail important : `strings.Split("Hello\n", "\n")` produit `["Hello", ""]` — un segment vide en fin de slice qui est un artefact du Split, pas un `\n` voulu par l'utilisateur. On le retire avant de boucler pour éviter d'afficher une ligne vide superflue à la fin.

Ensuite :
- Un segment non vide → on l'affiche en ASCII art.
- Un segment vide → c'est un `\n` intentionnel dans l'entrée, on affiche une ligne vide avec `fmt.Println()`.

Cela reproduit exactement le comportement attendu :
- `"Hello\nThere"` → deux blocs collés, sans ligne vide entre eux.
- `"Hello\n\nThere"` → deux blocs séparés par une ligne vide.

---

## Packages utilisés

| Package   | Usage |
|-----------|-------|
| `os`      | `os.Args` pour récupérer les arguments, `os.ReadFile` pour lire le fichier bannière, `os.Exit` pour quitter proprement en cas d'erreur |
| `fmt`     | `fmt.Print` et `fmt.Println` pour l'affichage |
| `strings` | `strings.ReplaceAll` pour convertir `\n` littéral, `strings.Split` pour découper la string |

Aucune bibliothèque externe n'est utilisée, conformément aux consignes du projet.

---

## Auteurs

Projet réalisé en trinôme à Zone 01 Normandie.

| Nom | Partie |
|-----|--------|
| Léandre | Entrée utilisateur (validation des arguments, conversion `\n`, vérification des caractères) |
| Menad | Traitement (lecture du fichier bannière, calcul des index, découpage en segments) |
| Léo | Affichage (rendu ASCII art ligne par ligne, gestion des sauts de ligne) |