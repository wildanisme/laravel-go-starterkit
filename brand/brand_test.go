package brand

import "testing"

func TestEveryBrandColourStaysReadable(t *testing.T) {
	colours := []string{"#000000", "#ffffff", "#ffff00", "#1d4ed8", "#b7791f", "#22c55e", "#f43f5e", "#0e7490", "#7c3aed", "#808080"}
	for _, colour := range colours {
		palette, ok := From(colour)
		if !ok {
			t.Fatalf("%s isn't read", colour)
		}
		for name, check := range map[string][2]string{
			"light accent on the page": {palette.Light.Accent, lightPaper.hex()},
			"light ink on the accent":  {palette.Light.Ink, palette.Light.Accent},
			"dark accent on the page":  {palette.Dark.Accent, darkPaper.hex()},
			"dark ink on the accent":   {palette.Dark.Ink, palette.Dark.Accent},
		} {
			if ratio := Contrast(check[0], check[1]); ratio < MinContrast {
				t.Errorf("%s: the %s is %.2f:1 (%s on %s)", colour, name, ratio, check[0], check[1])
			}
		}
	}
}

func TestAReadableColourKeepsItsLook(t *testing.T) {
	palette, _ := From("#1d4ed8")
	if palette.Light.Accent != "#1d4ed8" {
		t.Errorf("the light accent is %s, want the brand colour itself", palette.Light.Accent)
	}
}

func TestOnlyHexColoursAreRead(t *testing.T) {
	for _, value := range []string{"", "blue", "#12345", "#gggggg", "1d4ed8ff"} {
		if _, ok := From(value); ok {
			t.Errorf("%q was read as a colour", value)
		}
	}
}
