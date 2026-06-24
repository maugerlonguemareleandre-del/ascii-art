package test

import (
	"color/color"
	"testing"
)

// -- Couleurs nommées --

func TestGetColorRed(t *testing.T) {
	result := color.GetColor("red")
	expected := "\033[31m"
	if result != expected {
		t.Errorf("GetColor(\"red\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorBlue(t *testing.T) {
	result := color.GetColor("blue")
	expected := "\033[34m"
	if result != expected {
		t.Errorf("GetColor(\"blue\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorGreen(t *testing.T) {
	result := color.GetColor("green")
	expected := "\033[32m"
	if result != expected {
		t.Errorf("GetColor(\"green\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorBlack(t *testing.T) {
	result := color.GetColor("black")
	expected := "\033[30m"
	if result != expected {
		t.Errorf("GetColor(\"black\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorWhite(t *testing.T) {
	result := color.GetColor("white")
	expected := "\033[37m"
	if result != expected {
		t.Errorf("GetColor(\"white\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorOrange(t *testing.T) {
	result := color.GetColor("orange")
	expected := "\033[93m"
	if result != expected {
		t.Errorf("GetColor(\"orange\") = %q, attendu %q", result, expected)
	}
}

// -- Format RGB --

func TestGetColorRGB(t *testing.T) {
	result := color.GetColor("rgb(255,0,0)")
	expected := "\033[38;2;255;0;0m"
	if result != expected {
		t.Errorf("GetColor(\"rgb(255,0,0)\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorRGBWithSpaces(t *testing.T) {
	result := color.GetColor("rgb(0, 128, 255)")
	expected := "\033[38;2;0;128;255m"
	if result != expected {
		t.Errorf("GetColor(\"rgb(0, 128, 255)\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorRGBInvalid(t *testing.T) {
	result := color.GetColor("rgb(300,0,0)")
	if result != "" {
		t.Errorf("GetColor(\"rgb(300,0,0)\") = %q, attendu \"\" (valeur invalide)", result)
	}
}

// -- Format Hex --

func TestGetColorHex6(t *testing.T) {
	result := color.GetColor("#ff0000")
	expected := "\033[38;2;255;0;0m"
	if result != expected {
		t.Errorf("GetColor(\"#ff0000\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorHex3(t *testing.T) {
	result := color.GetColor("#f00")
	expected := "\033[38;2;255;0;0m"
	if result != expected {
		t.Errorf("GetColor(\"#f00\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorHexInvalid(t *testing.T) {
	result := color.GetColor("#zzzzzz")
	if result != "" {
		t.Errorf("GetColor(\"#zzzzzz\") = %q, attendu \"\" (hex invalide)", result)
	}
}

// -- Format ANSI 256 --

func TestGetColorANSI(t *testing.T) {
	result := color.GetColor("ansi(196)")
	expected := "\033[38;5;196m"
	if result != expected {
		t.Errorf("GetColor(\"ansi(196)\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorANSIBoundary(t *testing.T) {
	result := color.GetColor("ansi(0)")
	expected := "\033[38;5;0m"
	if result != expected {
		t.Errorf("GetColor(\"ansi(0)\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorANSIInvalid(t *testing.T) {
	result := color.GetColor("ansi(999)")
	if result != "" {
		t.Errorf("GetColor(\"ansi(999)\") = %q, attendu \"\" (valeur hors limites)", result)
	}
}

// -- Format HSL --

func TestGetColorHSL(t *testing.T) {
	result := color.GetColor("hsl(0,100%,50%)")
	expected := "\033[38;2;255;0;0m"
	if result != expected {
		t.Errorf("GetColor(\"hsl(0,100%%,50%%)\") = %q, attendu %q", result, expected)
	}
}

func TestGetColorHSLGray(t *testing.T) {
	result := color.GetColor("hsl(0,0%,50%)")
	expected := "\033[38;2;127;127;127m"
	if result != expected {
		t.Errorf("GetColor(\"hsl(0,0%%,50%%)\") = %q, attendu %q", result, expected)
	}
}

// -- Format inconnu --

func TestGetColorUnknown(t *testing.T) {
	result := color.GetColor("ultraviolet")
	if result != "" {
		t.Errorf("GetColor(\"ultraviolet\") = %q, attendu \"\" (format inconnu)", result)
	}
}

// -- Casse insensible --

func TestGetColorUpperCase(t *testing.T) {
	result := color.GetColor("RED")
	expected := "\033[31m"
	if result != expected {
		t.Errorf("GetColor(\"RED\") = %q, attendu %q", result, expected)
	}
}
