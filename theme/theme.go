// Package theme holds a company's colors. The superadmin sets them; every
// page of that company reads them.
package theme

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"

	"go.laravel.com/validation"
)

// Light and Dark are the neutrals of each mode. Their names say what the
// interface uses them for, not which gray they replace.
type Light struct {
	Panel  string `json:"panel"`
	Shell  string `json:"shell"`
	Border string `json:"border"`
	Text   string `json:"text"`
}

type Dark struct {
	Background string `json:"background"`
	Card       string `json:"card"`
	Shell      string `json:"shell"`
	Border     string `json:"border"`
	Text       string `json:"text"`
}

// Theme is comparable: a color left out is the default one, never empty.
type Theme struct {
	Accent string `json:"accent"`
	Light  Light  `json:"light"`
	Dark   Dark   `json:"dark"`
}

// Default is the palette of the Taller, which every company starts with.
func Default() Theme {
	return Theme{
		Accent: "#4f8cff",
		Light:  Light{Panel: "#f5f6f8", Shell: "#eceef2", Border: "#dde0e7", Text: "#1a1d23"},
		Dark:   Dark{Background: "#1a1d23", Card: "#222630", Shell: "#14161b", Border: "#2f3542", Text: "#eceef2"},
	}
}

// pattern is all a color may be: colors end up inside a style tag.
var pattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Valid reports whether color is a #rrggbb value.
func Valid(color string) bool { return pattern.MatchString(color) }

// Parse reads what the tenants table stores. Whatever is missing or is not a
// color becomes the default, so a bad value can never reach a page.
func Parse(raw *string) Theme {
	theme := Default()
	if raw == nil || *raw == "" {
		return theme
	}

	var stored Theme
	if json.Unmarshal([]byte(*raw), &stored) != nil {
		return theme
	}

	merge(&theme, stored)

	return theme
}

// Encode is the text the tenants table stores.
func Encode(theme Theme) string {
	raw, _ := json.Marshal(theme)

	return string(raw)
}

// colors lists every color of the theme with its form field and the default it falls back to.
type color struct {
	field string
	value *string
}

func fields(t *Theme) []color {
	return []color{
		{"accent", &t.Accent},
		{"light_panel", &t.Light.Panel}, {"light_shell", &t.Light.Shell}, {"light_border", &t.Light.Border}, {"light_text", &t.Light.Text},
		{"dark_background", &t.Dark.Background}, {"dark_card", &t.Dark.Card}, {"dark_shell", &t.Dark.Shell},
		{"dark_border", &t.Dark.Border}, {"dark_text", &t.Dark.Text},
	}
}

// merge copies each valid color of stored over theme.
func merge(theme *Theme, stored Theme) {
	from := fields(&stored)
	for i, to := range fields(theme) {
		if Valid(*from[i].value) {
			*to.value = *from[i].value
		}
	}
}

// FromForm builds a theme from the form's values, by field name. An empty
// value means "the default". Fields that are not colors are reported.
func FromForm(values map[string]string) (Theme, validation.Errors) {
	theme := Default()
	var invalid validation.Errors

	for _, c := range fields(&theme) {
		given := values[c.field]
		switch {
		case given == "":
		case Valid(given):
			*c.value = given
		default:
			invalid.Add(c.field, "Elige un color con el formato #rrggbb.")
		}
	}
	if len(invalid) > 0 {
		return Default(), invalid
	}

	return theme, Validate(theme)
}

// minContrast is what WCAG asks of normal text.
const minContrast = 4.5

// Validate refuses combinations that would leave the interface unreadable:
// the text of each mode must stand out from the surfaces it is drawn on.
func Validate(theme Theme) validation.Errors {
	var invalid validation.Errors

	check := func(field, text string, surfaces ...string) {
		for _, surface := range surfaces {
			if contrast(text, surface) < minContrast {
				invalid.Add(field, "El texto no se lee sobre las superficies de este modo: aumenta el contraste.")

				return
			}
		}
	}
	check("light_text", theme.Light.Text, "#ffffff", theme.Light.Panel, theme.Light.Shell)
	check("dark_text", theme.Dark.Text, theme.Dark.Background, theme.Dark.Card, theme.Dark.Shell)

	if len(invalid) == 0 {
		return nil
	}

	return invalid
}

// contrast is the WCAG contrast ratio between two #rrggbb colors.
func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}

	return (la + 0.05) / (lb + 0.05)
}

func luminance(color string) float64 {
	n, _ := strconv.ParseUint(color[1:], 16, 32)
	channel := func(v uint64) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}

		return math.Pow((c+0.055)/1.055, 2.4)
	}

	return 0.2126*channel(n>>16&255) + 0.7152*channel(n>>8&255) + 0.0722*channel(n&255)
}
