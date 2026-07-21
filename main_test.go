package main

import (
	"os"
	"testing"
)

func TestIsValidBanner(t *testing.T) {
	tests := []struct {
		name     string
		banner   string
		expected bool
	}{
		{"standard", "standard", true},
		{"shadow", "shadow", true},
		{"thinkertoy", "thinkertoy", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidBanner(tt.banner)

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
		expectedInput  string
		expectedBanner string
		expectedValid  bool
	}{
		{
			name:           "single string",
			args:           []string{"hello"},
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "standard banner",
			args:           []string{"hello", "standard"},
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "shadow banner",
			args:           []string{"hello", "shadow"},
			expectedInput:  "hello",
			expectedBanner: "shadow",
			expectedValid:  true,
		},
		{
			name:           "thinkertoy banner",
			args:           []string{"hello", "thinkertoy"},
			expectedInput:  "hello",
			expectedBanner: "thinkertoy",
			expectedValid:  true,
		},
		{
			name:          "invalid banner",
			args:          []string{"hello", "invalid"},
			expectedValid: false,
		},
		{
			name:          "no arguments",
			args:          []string{},
			expectedValid: false,
		},
		{
			name:          "too many arguments",
			args:          []string{"hello", "standard", "extra"},
			expectedValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, banner, valid := parseArguments(tt.args)

			if valid != tt.expectedValid {
				t.Errorf("valid: expected %v, got %v", tt.expectedValid, valid)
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

func TestIsValidInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"simple", "hello", true},
		{"with newline", "hello\nworld", true},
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

func TestGenerateASCII(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		bannerPath   string
		expectedPath string
	}{
		{
			name:         "standard",
			input:        "hello",
			bannerPath:   "fonts/standard.txt",
			expectedPath: "testdata/hello_standard.txt",
		},
		{
			name:         "shadow",
			input:        "hello",
			bannerPath:   "fonts/shadow.txt",
			expectedPath: "testdata/hello_shadow.txt",
		},
		{
			name:         "thinkertoy",
			input:        "hello",
			bannerPath:   "fonts/thinkertoy.txt",
			expectedPath: "testdata/hello_thinkertoy.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			banner, err := loadBanner(tt.bannerPath)
			if err != nil {
				t.Fatalf("could not load banner: %v", err)
			}

			expected, err := os.ReadFile(tt.expectedPath)
			if err != nil {
				t.Fatalf("could not read expected file: %v", err)
			}

			result := generateASCII(tt.input, banner)

			if result != string(expected) {
				t.Errorf(
					"unexpected ASCII output\nexpected:\n%q\ngot:\n%q",
					string(expected),
					result,
				)
			}
		})
	}
}
func TestLoadBannerInvalidFile(t *testing.T) {
	_, err := loadBanner("fonts/does_not_exist.txt")

	if err == nil {
		t.Error("expected an error, got nil")
	}
}
func TestGenerateASCIIEmptyString(t *testing.T) {
	banner, err := loadBanner("fonts/standard.txt")
	if err != nil {
		t.Fatal(err)
	}

	result := generateASCII("", banner)

	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}
func TestGenerateASCIINewline(t *testing.T) {
	banner, err := loadBanner("fonts/standard.txt")
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile("testdata/hello_newline.txt")
	if err != nil {
		t.Fatal(err)
	}

	result := generateASCII("Hello\nThere", banner)

	if result != string(expected) {
		t.Errorf("expected:\n%q\ngot:\n%q", string(expected), result)
	}
}
func TestGenerateASCIIDoubleNewline(t *testing.T) {
	banner, err := loadBanner("fonts/standard.txt")
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile("testdata/hello_double_newline.txt")
	if err != nil {
		t.Fatal(err)
	}

	result := generateASCII("Hello\n\nThere", banner)

	if result != string(expected) {
		t.Errorf("expected:\n%q\ngot:\n%q", string(expected), result)
	}
}
