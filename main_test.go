package main

import (
	"strings"
	"testing"
)

func TestIsValidAlign(t *testing.T) {
	tests := []struct {
		name     string
		align    string
		expected bool
	}{
		{"left", "left", true},
		{"right", "right", true},
		{"center", "center", true},
		{"justify", "justify", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidAlign(tt.align)

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
func TestParseArguments(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedAlign  string
		expectedInput  string
		expectedBanner string
		expectedValid  bool
	}{
		{
			name:           "single string",
			args:           []string{"hello"},
			expectedAlign:  "left",
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "string with banner",
			args:           []string{"hello", "shadow"},
			expectedAlign:  "left",
			expectedInput:  "hello",
			expectedBanner: "shadow",
			expectedValid:  true,
		},
		{
			name:           "align with default banner",
			args:           []string{"--align=center", "hello"},
			expectedAlign:  "center",
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "align with banner",
			args:           []string{"--align=right", "hello", "thinkertoy"},
			expectedAlign:  "right",
			expectedInput:  "hello",
			expectedBanner: "thinkertoy",
			expectedValid:  true,
		},
		{
			name:          "invalid align",
			args:          []string{"--align=invalid", "hello", "standard"},
			expectedValid: false,
		},
		{
			name:          "wrong flag format",
			args:          []string{"--align", "hello", "standard"},
			expectedValid: false,
		},
		{
			name:          "invalid banner",
			args:          []string{"--align=left", "hello", "invalid"},
			expectedValid: false,
		},
		{
			name:          "no arguments",
			args:          []string{},
			expectedValid: false,
		},
		{
			name:          "too many arguments",
			args:          []string{"--align=left", "hello", "standard", "extra"},
			expectedValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			align, input, banner, valid := parseArguments(tt.args)

			if valid != tt.expectedValid {
				t.Errorf("valid: expected %v, got %v", tt.expectedValid, valid)
			}

			if align != tt.expectedAlign {
				t.Errorf("align: expected %q, got %q", tt.expectedAlign, align)
			}

			if input != tt.expectedInput {
				t.Errorf("input: expected %q, got %q", tt.expectedInput, input)
			}

			if banner != tt.expectedBanner {
				t.Errorf("banner: expected %q, got %q", tt.expectedBanner, banner)
			}
		})
	}
}
func TestGenerateJustifiedASCII(t *testing.T) {
	banner, err := loadBanner("fonts/shadow.txt")
	if err != nil {
		t.Fatal(err)
	}

	terminalWidth := 120
	result := generateJustifiedASCII("how are you", banner, terminalWidth)

	lines := strings.Split(strings.TrimSuffix(result, "\n"), "\n")

	if len(lines) != 8 {
		t.Fatalf("expected 8 lines, got %d", len(lines))
	}

	for index, line := range lines {
		if len(line) != terminalWidth {
			t.Errorf(
				"line %d: expected width %d, got %d",
				index+1,
				terminalWidth,
				len(line),
			)
		}
	}
}
func TestIsValidInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"simple", "hello", true},
		{"newline", "hello\nworld", true},
		{"symbols", "!@#$%^&*()", true},
		{"accent", "héllo", false},
		{"emoji", "hello😀", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidInput(tt.input)

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
func TestLoadBannerInvalidFile(t *testing.T) {
	_, err := loadBanner("fonts/notfound.txt")

	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestLoadBannerValidFile(t *testing.T) {
	banner, err := loadBanner("fonts/standard.txt")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(banner) == 0 {
		t.Error("banner should not be empty")
	}
}
func TestGenerateASCIIEmptyString(t *testing.T) {
	banner, _ := loadBanner("fonts/standard.txt")

	result := generateASCII("", banner)

	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}
func TestApplyAlignment(t *testing.T) {
	text := "hello\n"

	left := applyAlignment(text, "left", 80)
	center := applyAlignment(text, "center", 80)
	right := applyAlignment(text, "right", 80)

	if left != text {
		t.Error("left alignment failed")
	}

	if len(center) <= len(text) {
		t.Error("center alignment failed")
	}

	if len(right) <= len(text) {
		t.Error("right alignment failed")
	}
}
