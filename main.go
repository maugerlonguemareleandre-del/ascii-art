package main

import (
	"fmt"
	"os"
	"strings"
)

const usage = `Usage: go run . [OPTION] [STRING] [BANNER]

EX: go run . --output=<fileName.txt> something standard`

func main() {
	outputFile, input, bannerName, valid := parseArguments(os.Args[1:])
	if !valid {
		fmt.Println(usage)
		return
	}

	input = strings.ReplaceAll(input, "\\n", "\n")

	if !isValidInput(input) {
		fmt.Println("Error: invalid character in input")
		return
	}

	banner, err := loadBanner("fonts/" + bannerName + ".txt")
	if err != nil {
		fmt.Println("Error: could not load banner file:", err)
		return
	}

	result := generateASCII(input, banner)

	if outputFile != "" {
		err = os.WriteFile(outputFile, []byte(result), 0644)
		if err != nil {
			fmt.Println("Error: could not write output file:", err)
		}
		return
	}

	fmt.Print(result)
}

func parseArguments(args []string) (string, string, string, bool) {
	bannerName := "standard"

	switch len(args) {
	case 1:
		if strings.HasPrefix(args[0], "--") {
			return "", "", "", false
		}

		return "", args[0], bannerName, true

	case 2:
		if strings.HasPrefix(args[0], "--output=") {
			outputFile := strings.TrimPrefix(args[0], "--output=")

			if !isValidOutputFile(outputFile) {
				return "", "", "", false
			}

			return outputFile, args[1], bannerName, true
		}

		if strings.HasPrefix(args[0], "--") {
			return "", "", "", false
		}

		return "", args[0], args[1], true

	case 3:
		if !strings.HasPrefix(args[0], "--output=") {
			return "", "", "", false
		}

		outputFile := strings.TrimPrefix(args[0], "--output=")

		if !isValidOutputFile(outputFile) {
			return "", "", "", false
		}

		return outputFile, args[1], args[2], true

	default:
		return "", "", "", false
	}
}

func isValidOutputFile(fileName string) bool {
	return fileName != "" &&
		strings.HasSuffix(fileName, ".txt") &&
		!strings.Contains(fileName, "=")
}

func isValidInput(input string) bool {
	for _, char := range input {
		if (char < 32 || char > 126) && char != '\n' {
			return false
		}
	}

	return true
}

func loadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	return strings.Split(content, "\n"), nil
}

func generateASCII(input string, banner []string) string {
	var result strings.Builder

	if input == "" {
		return ""
	}

	segments := strings.Split(input, "\n")

	for index, segment := range segments {
		if segment != "" {
			result.WriteString(renderLine(segment, banner))
		} else if index < len(segments)-1 {
			result.WriteByte('\n')
		}
	}

	return result.String()
}

func renderLine(text string, banner []string) string {
	var result strings.Builder

	for row := 0; row < 8; row++ {
		for _, char := range text {
			index := (int(char)-32)*9 + 1

			if index+row < len(banner) {
				result.WriteString(banner[index+row])
			}
		}

		result.WriteByte('\n')
	}

	return result.String()
}
