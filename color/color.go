package color

import (
	"fmt"
	"strconv"
	"strings"
)

// getColor reçoit une couleur dans différents formats et retourne le code ANSI.
// Formats supportés :
//   - Nom       : "red", "blue", "green"...
//   - RGB       : "rgb(255,0,0)"
//   - Hex       : "#ff0000" ou "#f00"
//   - ANSI 256  : "ansi(196)"
//   - HSL       : "hsl(0,100%,50%)" → converti en RGB puis en ANSI
//
// Si le format n'est pas reconnu, on retourne une chaîne vide.
func GetColor(color string) string {
	color = strings.ToLower(strings.TrimSpace(color))

	// -- Couleurs nommées --
	switch color {
	case "black":
		return "\033[30m"
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "magenta":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	case "orange":
		return "\033[93m"
	case "white":
		return "\033[37m"
	}

	// -- RGB : rgb(255,0,0) --
	if strings.HasPrefix(color, "rgb(") && strings.HasSuffix(color, ")") {
		// On retire "rgb(" et ")"
		inner := color[4 : len(color)-1]
		parts := strings.Split(inner, ",")
		if len(parts) == 3 {
			r, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err1 == nil && err2 == nil && err3 == nil {
				if r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 {
					return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
				}
			}
		}
	}

	// -- Hex : #ff0000 ou #f00 --
	if strings.HasPrefix(color, "#") {
		hex := color[1:]
		var r, g, b int64
		var err error
		if len(hex) == 6 {
			r, err = strconv.ParseInt(hex[0:2], 16, 32)
			if err != nil {
				return ""
			}
			g, err = strconv.ParseInt(hex[2:4], 16, 32)
			if err != nil {
				return ""
			}
			b, err = strconv.ParseInt(hex[4:6], 16, 32)
			if err != nil {
				return ""
			}
		} else if len(hex) == 3 {
			r, err = strconv.ParseInt(string(hex[0])+string(hex[0]), 16, 32)
			if err != nil {
				return ""
			}
			g, err = strconv.ParseInt(string(hex[1])+string(hex[1]), 16, 32)
			if err != nil {
				return ""
			}
			b, err = strconv.ParseInt(string(hex[2])+string(hex[2]), 16, 32)
			if err != nil {
				return ""
			}
		} else {
			return ""
		}
		return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
	}

	// -- ANSI 256 : ansi(196) --
	if strings.HasPrefix(color, "ansi(") && strings.HasSuffix(color, ")") {
		inner := color[5 : len(color)-1]
		n, err := strconv.Atoi(strings.TrimSpace(inner))
		if err == nil && n >= 0 && n <= 255 {
			return fmt.Sprintf("\033[38;5;%dm", n)
		}
	}

	// -- HSL : hsl(0,100%,50%) → on convertit en RGB d'abord --
	if strings.HasPrefix(color, "hsl(") && strings.HasSuffix(color, ")") {
		inner := color[4 : len(color)-1]
		parts := strings.Split(inner, ",")
		if len(parts) == 3 {
			h, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			sStr := strings.TrimSuffix(strings.TrimSpace(parts[1]), "%")
			lStr := strings.TrimSuffix(strings.TrimSpace(parts[2]), "%")
			s, err2 := strconv.ParseFloat(sStr, 64)
			l, err3 := strconv.ParseFloat(lStr, 64)
			if err1 == nil && err2 == nil && err3 == nil {
				r, g, b := hslToRgb(h, s/100, l/100)
				return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
			}
		}
	}

	return ""
}

// hslToRgb convertit une couleur HSL en RGB.
// h : teinte 0-360, s : saturation 0-1, l : luminosité 0-1
// Retourne r, g, b entre 0 et 255.
func hslToRgb(h, s, l float64) (int, int, int) {
	h = h / 360.0

	var r, g, b float64

	if s == 0 {
		// Gris : r = g = b = l
		r = l
		g = l
		b = l
	} else {
		var q float64
		if l < 0.5 {
			q = l * (1 + s)
		} else {
			q = l + s - l*s
		}
		p := 2*l - q
		r = hueToRgb(p, q, h+1.0/3.0)
		g = hueToRgb(p, q, h)
		b = hueToRgb(p, q, h-1.0/3.0)
	}

	return int(r * 255), int(g * 255), int(b * 255)
}

// hueToRgb est une fonction helper pour hslToRgb.
func hueToRgb(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6*t
	}
	if t < 1.0/2.0 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6
	}
	return p
}
