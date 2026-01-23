package internal

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Color struct {
	R, G, B uint8
}

/*func (c *Color) String() string {
	if !c.Exists {
		return ""
	}
	return fmt.Sprintf("rgb(%d,%d,%d)", c.R, c.G, c.B)
}*/

/*func (c *Color) Set(value string) error {
	col, err := parseColor(value)
	if err != nil {
		return err
	}
	*c = col
	return nil
}*/

func ParseColor(s string) (Color, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch {
	case strings.HasPrefix(s, "#"):
		return parseHex(s)
	case strings.HasPrefix(s, "rgb"):
		return parseRGB(s)
	case strings.HasPrefix(s, "hsl"):
		return parseHSL(s)
	default:
		return parseNamed(s)
	}
}

func parseHex(s string) (Color, error) {
	s = strings.TrimPrefix(s, "#")

	if len(s) != 6 {
		return Color{}, fmt.Errorf("invalid hex color")
	}

	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{}, err
	}

	return Color{
		R: uint8(v >> 16),
		G: uint8(v >> 8 & 0xff),
		B: uint8(v & 0xff),
	}, nil
}

func parseRGB(s string) (Color, error) {
	re := regexp.MustCompile(`rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return Color{}, fmt.Errorf("invalid rgb() format")
	}

	r, _ := strconv.Atoi(m[1])
	g, _ := strconv.Atoi(m[2])
	b, _ := strconv.Atoi(m[3])

	if r > 255 || g > 255 || b > 255 {
		return Color{}, fmt.Errorf("rgb value out of range")
	}

	return Color{uint8(r), uint8(g), uint8(b)}, nil
}

func parseHSL(s string) (Color, error) {
	re := regexp.MustCompile(`hsl\(\s*(\d+)\s*,\s*(\d+)%\s*,\s*(\d+)%\s*\)`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return Color{}, fmt.Errorf("invalid hsl() format")
	}

	h, _ := strconv.Atoi(m[1])
	s2, _ := strconv.Atoi(m[2])
	l, _ := strconv.Atoi(m[3])

	return hslToRGB(h, s2, l), nil
}

func hslToRGB(h, s, l int) Color {
	hf := float64(h) / 360
	sf := float64(s) / 100
	lf := float64(l) / 100

	var r, g, b float64

	if sf == 0 {
		r, g, b = lf, lf, lf
	} else {
		q := lf * (1 + sf)
		if lf >= 0.5 {
			q = lf + sf - lf*sf
		}
		p := 2*lf - q

		r = hue(p, q, hf+1.0/3)
		g = hue(p, q, hf)
		b = hue(p, q, hf-1.0/3)
	}

	return Color{
		uint8(r * 255),
		uint8(g * 255),
		uint8(b * 255),
	}
}

func hue(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	default:
		return p
	}
}

/*func rgbANSI(c Color, text string) string {
	return fmt.Sprintf(
		"\033[38;2;%d;%d;%dm%s\033[0m",
		c.R, c.G, c.B, text,
	)
}*/

func parseNamed(s string) (Color, error) {
	// Define a small map of named colors
	namedColors := map[string][3]uint8{
		"black":   {0, 0, 0},
		"white":   {255, 255, 255},
		"red":     {255, 0, 0},
		"green":   {0, 255, 0},
		"blue":    {0, 0, 255},
		"yellow":  {255, 255, 0},
		"cyan":    {0, 255, 255},
		"magenta": {255, 0, 255},
		"gray":    {128, 128, 128},
		"orange":  {255, 165, 0},
		"purple":  {128, 0, 128},
	}

	rgb, ok := namedColors[s]
	if !ok {
		return Color{}, fmt.Errorf("unknown color name: %s. Valid colors are: black, white, red, green, blue, yellow, cyan, magenta, gray, orange or purple.\nPlease use one of those named colors or use a different color format.\n", s)
	}

	return Color{R: rgb[0], G: rgb[1], B: rgb[2]}, nil
}
