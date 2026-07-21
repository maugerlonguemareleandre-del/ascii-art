package main

import (
	"fmt"
	"os"
	"strings"
)

const usage = `Usage: go run . [STRING] [BANNER]

EX: go run . something standard`

func main() {
	input, bannerName, valid := parseArguments(os.Args[1:])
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

	fmt.Print(generateASCII(input, banner))
}

func parseArguments(args []string) (string, string, bool) {
	bannerName := "standard"

	switch len(args) {
	case 1:
		return args[0], bannerName, true

	case 2:
		if !isValidBanner(args[1]) {
			return "", "", false
		}

		return args[0], args[1], true

	default:
		return "", "", false
	}
}

func isValidBanner(bannerName string) bool {
	return bannerName == "standard" ||
		bannerName == "shadow" ||
		bannerName == "thinkertoy"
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