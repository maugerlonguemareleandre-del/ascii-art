package main

import (
	"os"
	"testing"
)

func TestIsValidOutputFile(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid", "banner.txt", true},
		{"empty", "", false},
		{"pdf", "banner.pdf", false},
		{"double_equal", "=banner.txt", false},
		{"no_extension", "banner", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidOutputFile(tt.input)

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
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
		{"newline", "hello\nworld", true},
		{"ascii", "!@#$%^&*()", true},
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
func TestParseArguments(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectedInput  string
		expectedBanner string
		expectedValid  bool
	}{
		{
			name:           "single string",
			args:           []string{"hello"},
			expectedOutput: "",
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "string with banner",
			args:           []string{"hello", "shadow"},
			expectedOutput: "",
			expectedInput:  "hello",
			expectedBanner: "shadow",
			expectedValid:  true,
		},
		{
			name:           "output with default banner",
			args:           []string{"--output=banner.txt", "hello"},
			expectedOutput: "banner.txt",
			expectedInput:  "hello",
			expectedBanner: "standard",
			expectedValid:  true,
		},
		{
			name:           "output with banner",
			args:           []string{"--output=banner.txt", "hello", "thinkertoy"},
			expectedOutput: "banner.txt",
			expectedInput:  "hello",
			expectedBanner: "thinkertoy",
			expectedValid:  true,
		},
		{
			name:          "output flag without equal",
			args:          []string{"--output", "banner.txt", "hello"},
			expectedValid: false,
		},
		{
			name:          "empty output filename",
			args:          []string{"--output=", "hello"},
			expectedValid: false,
		},
		{
			name:          "wrong extension",
			args:          []string{"--output=banner.pdf", "hello"},
			expectedValid: false,
		},
		{
			name:          "unknown flag",
			args:          []string{"--wrong=banner.txt", "hello"},
			expectedValid: false,
		},
		{
			name:          "too many arguments",
			args:          []string{"--output=banner.txt", "hello", "standard", "extra"},
			expectedValid: false,
		},
		{
			name:          "no arguments",
			args:          []string{},
			expectedValid: false,
		},
		{
			name:          "flag alone",
			args:          []string{"--output=test.txt"},
			expectedValid: false,
		},
		{
			name:          "invalid output file with banner",
			args:          []string{"--output=test.pdf", "hello", "standard"},
			expectedValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, input, banner, valid := parseArguments(tt.args)

			if valid != tt.expectedValid {
				t.Errorf("valid: expected %v, got %v", tt.expectedValid, valid)
			}

			if output != tt.expectedOutput {
				t.Errorf("output: expected %q, got %q", tt.expectedOutput, output)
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

			expectedData, err := os.ReadFile(tt.expectedPath)
			if err != nil {
				t.Fatalf("could not read expected file: %v", err)
			}

			result := generateASCII(tt.input, banner)
			expected := string(expectedData)

			if result != expected {
				t.Errorf(
					"unexpected ASCII output\nexpected:\n%q\ngot:\n%q",
					expected,
					result,
				)
			}
		})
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
func TestLoadBannerInvalidFile(t *testing.T) {
	_, err := loadBanner("fonts/does_not_exist.txt")

	if err == nil {
		t.Error("expected an error, got nil")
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
