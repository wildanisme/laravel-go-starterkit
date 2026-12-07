// Package brand turns the site's brand colour into the accent tones of the
// light and dark themes, keeping the hue while moving lightness until text
// stays readable: the accent against the page, and text on the accent.
package brand

import (
	"fmt"
	"math"
	"strconv"
)

// Tones are the accent colours of one theme, as #rrggbb.
type Tones struct {
	Accent string `json:"accent"`
	// Ink is the text on the accent, such as a button's label.
	Ink string `json:"ink"`
	// Soft is a pale wash of the accent, for selected rows and badges.
	Soft string `json:"soft"`
}

type Palette struct {
	Light Tones `json:"light"`
	Dark  Tones `json:"dark"`
}

// MinContrast is WCAG's AA ratio for body text.
const MinContrast = 4.5

// The themes' page backgrounds, --color-paper in resources/css/tokens.css.
var (
	lightPaper = oklch{0.98, 0.006, 85}
	darkPaper  = oklch{0.17, 0.008, 250}
	lightText  = oklch{0.99, 0.01, 85}
	darkText   = oklch{0.18, 0.02, 75}
)

// From derives the palette of a #rrggbb colour; ok is false for anything
// else.
func From(hex string) (palette Palette, ok bool) {
	rgb, ok := parse(hex)
	if !ok {
		return Palette{}, false
	}
	base := rgb.oklch()

	light := base
	light.l = math.Min(light.l, 0.6)
	for light.l > 0.05 && Contrast(light.hex(), lightPaper.hex()) < MinContrast {
		light.l -= 0.01
	}

	dark := base
	dark.l = math.Max(dark.l, 0.72)
	for dark.l < 0.98 && Contrast(dark.hex(), darkPaper.hex()) < MinContrast {
		dark.l += 0.01
	}

	return Palette{
		Light: Tones{Accent: light.hex(), Ink: inkOn(light), Soft: oklch{0.94, math.Min(base.c, 0.045), base.h}.hex()},
		Dark:  Tones{Accent: dark.hex(), Ink: inkOn(dark), Soft: oklch{0.29, math.Min(base.c, 0.05), base.h}.hex()},
	}, true
}

// inkOn picks whichever of the themes' light and dark text reads better on
// accent.
func inkOn(accent oklch) string {
	if Contrast(lightText.hex(), accent.hex()) >= Contrast(darkText.hex(), accent.hex()) {
		return lightText.hex()
	}

	return darkText.hex()
}

// Contrast is the WCAG contrast ratio of two #rrggbb colours.
func Contrast(a, b string) float64 {
	x, _ := parse(a)
	y, _ := parse(b)

	return contrast(x, y)
}

type srgb struct{ r, g, b float64 }

type oklch struct{ l, c, h float64 }

func parse(hex string) (srgb, bool) {
	if len(hex) != 7 || hex[0] != '#' {
		return srgb{}, false
	}
	value, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return srgb{}, false
	}

	return srgb{float64(value>>16&0xff) / 255, float64(value>>8&0xff) / 255, float64(value&0xff) / 255}, true
}

func toLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}

	return math.Pow((c+0.055)/1.055, 2.4)
}

func fromLinear(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}

	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

func luminance(c srgb) float64 {
	return 0.2126*toLinear(c.r) + 0.7152*toLinear(c.g) + 0.0722*toLinear(c.b)
}

func contrast(a, b srgb) float64 {
	x, y := luminance(a), luminance(b)

	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

func (c srgb) oklch() oklch {
	r, g, b := toLinear(c.r), toLinear(c.g), toLinear(c.b)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)

	L := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s

	return oklch{L, math.Hypot(A, B), math.Mod(math.Atan2(B, A)*180/math.Pi+360, 360)}
}

// rgb converts to sRGB, lowering chroma until the colour fits, so the hue
// and lightness survive.
func (o oklch) rgb() srgb {
	for c := o.c; ; c -= 0.002 {
		if c < 0 {
			c = 0
		}
		r, g, b, inside := oklchToLinear(o.l, c, o.h)
		if inside || c == 0 {
			clamp := func(v float64) float64 { return math.Min(1, math.Max(0, fromLinear(v))) }

			return srgb{clamp(r), clamp(g), clamp(b)}
		}
	}
}

func oklchToLinear(L, C, H float64) (r, g, b float64, inside bool) {
	A, B := C*math.Cos(H*math.Pi/180), C*math.Sin(H*math.Pi/180)
	l := math.Pow(L+0.3963377774*A+0.2158037573*B, 3)
	m := math.Pow(L-0.1055613458*A-0.0638541728*B, 3)
	s := math.Pow(L-0.0894841775*A-1.2914855480*B, 3)

	r = 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g = -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	b = -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	const e = 1e-4
	inside = r >= -e && r <= 1+e && g >= -e && g <= 1+e && b >= -e && b <= 1+e

	return r, g, b, inside
}

func (o oklch) hex() string {
	c := o.rgb()
	to := func(v float64) int { return int(math.Round(v * 255)) }

	return fmt.Sprintf("#%02x%02x%02x", to(c.r), to(c.g), to(c.b))
}
