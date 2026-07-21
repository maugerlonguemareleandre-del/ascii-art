package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const usage = `Usage: go run . [OPTION] [STRING] [BANNER]

Example: go run . --align=right something standard`

func main() {
	align, input, bannerName, valid := parseArguments(os.Args[1:])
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

	terminalWidth := getTerminalWidth()

	if align == "justify" {
		fmt.Print(generateJustifiedASCII(input, banner, terminalWidth))
		return
	}

	result := generateASCII(input, banner)

	fmt.Print(applyAlignment(result, align, terminalWidth))
}

func parseArguments(args []string) (string, string, string, bool) {
	align := "left"
	bannerName := "standard"

	switch len(args) {
	case 1:
		return align, args[0], bannerName, true

	case 2:
		if strings.HasPrefix(args[0], "--align=") {
			align = strings.TrimPrefix(args[0], "--align=")

			if !isValidAlign(align) {
				return "", "", "", false
			}

			return align, args[1], bannerName, true
		}

		if !isValidBanner(args[1]) {
			return "", "", "", false
		}

		return align, args[0], args[1], true

	case 3:
		if !strings.HasPrefix(args[0], "--align=") {
			return "", "", "", false
		}

		align = strings.TrimPrefix(args[0], "--align=")

		if !isValidAlign(align) || !isValidBanner(args[2]) {
			return "", "", "", false
		}

		return align, args[1], args[2], true

	default:
		return "", "", "", false
	}
}

func isValidAlign(align string) bool {
	return align == "left" ||
		align == "right" ||
		align == "center" ||
		align == "justify"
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

func getTerminalWidth() int {
	command := exec.Command("stty", "size")
	command.Stdin = os.Stdin

	output, err := command.Output()
	if err != nil {
		return 80
	}

	fields := strings.Fields(string(output))
	if len(fields) != 2 {
		return 80
	}

	width, err := strconv.Atoi(fields[1])
	if err != nil || width <= 0 {
		return 80
	}

	return width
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

func applyAlignment(asciiArt string, align string, terminalWidth int) string {
	if align == "left" || align == "justify" {
		return asciiArt
	}

	lines := strings.Split(asciiArt, "\n")

	var result strings.Builder

	for _, line := range lines {
		if line == "" {
			result.WriteByte('\n')
			continue
		}

		lineWidth := len(line)
		padding := 0

		switch align {
		case "center":
			padding = (terminalWidth - lineWidth) / 2
		case "right":
			padding = terminalWidth - lineWidth
		}

		if padding < 0 {
			padding = 0
		}

		result.WriteString(strings.Repeat(" ", padding))
		result.WriteString(line)
		result.WriteByte('\n')
	}

	return result.String()
}
func generateJustifiedASCII(input string, banner []string, terminalWidth int) string {
	segments := strings.Split(input, "\n")
	var result strings.Builder

	for segmentIndex, segment := range segments {
		if segment == "" {
			if segmentIndex < len(segments)-1 {
				result.WriteByte('\n')
			}
			continue
		}

		words := strings.Fields(segment)

		if len(words) <= 1 {
			result.WriteString(renderLine(segment, banner))
			continue
		}

		wordLines := make([][]string, len(words))

		for wordIndex, word := range words {
			renderedWord := strings.TrimSuffix(renderLine(word, banner), "\n")
			lines := strings.Split(renderedWord, "\n")

			for row := range lines {
				lines[row] = strings.TrimRight(lines[row], " ")
			}

			wordLines[wordIndex] = lines
		}

		gaps := len(words) - 1

		for row := 0; row < 8; row++ {
			totalWordsWidth := 0

			for wordIndex := range wordLines {
				totalWordsWidth += len(wordLines[wordIndex][row])
			}

			availableSpaces := terminalWidth - totalWordsWidth

			if availableSpaces < gaps {
				result.WriteString(
					strings.TrimRight(
						strings.Split(
							strings.TrimSuffix(renderLine(segment, banner), "\n"),
							"\n",
						)[row],
						" ",
					),
				)
				result.WriteByte('\n')
				continue
			}

			baseSpaces := availableSpaces / gaps
			extraSpaces := availableSpaces % gaps

			for wordIndex := range wordLines {
				result.WriteString(wordLines[wordIndex][row])

				if wordIndex < gaps {
					spaces := baseSpaces

					if wordIndex < extraSpaces {
						spaces++
					}

					result.WriteString(strings.Repeat(" ", spaces))
				}
			}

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
