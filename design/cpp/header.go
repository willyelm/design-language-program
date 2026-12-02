// Package cpp exports demo theme tokens to C++.
package cpp

import (
	"fmt"
	"math"
	"strings"

	"programable-design-language/design"
)

type color struct {
	r, g, b, alpha float64
	accent         *design.AccentColor
}

type palette struct {
	language design.Language
	scheme   string
}

func Transform() design.Transform {
	return func(language design.Language) (string, error) {
		var out strings.Builder
		out.WriteString("#pragma once\n\nnamespace theme {\n")
		out.WriteString("struct Color { int r, g, b, a; bool dynamic; double hue, saturation, lightness, factor; bool usesLightness; };\n")
		colors := []struct {
			name string
			ref  design.UseRef
		}{
			{"text", design.Use("fgColor", "primary")},
			{"canvas", design.Use("bgColor", "canvas")}, {"canvasUpper", design.Use("bgColor", "canvasUpper")},
			{"canvasLower", design.Use("bgColor", "canvasLower")}, {"panel", design.Use("bgColor", "panel")},
			{"control", design.Use("bgColor", "control")}, {"controlHover", design.Use("bgColor", "controlHover")},
			{"highlight", design.Use("bgColor", "highlight")}, {"recessed", design.Use("bgColor", "recessed")},
			{"accent", design.UseColor("accent")}, {"accentTint", design.UseColor("accentTint")},
			{"accentTintHover", design.UseColor("accentTintHover")}, {"onAccent", design.UseColor("onAccent")},
			{"muted", design.UseColor("muted")}, {"orb", design.UseColor("accentDecorative")},
			{"orbHighlight", design.UseColor("accentHighlight")}, {"orbShade", design.UseColor("accentShade")},
		}
		out.WriteString("struct ColorToken { const char* name; Color value; };\n")
		for _, scheme := range []string{"light", "dark"} {
			p := palette{language: language, scheme: scheme}
			fmt.Fprintf(&out, "inline constexpr ColorToken %s[]{\n", scheme)
			for _, key := range colors {
				resolved, err := p.resolve(key.ref, map[design.UseRef]bool{})
				if err != nil {
					return "", fmt.Errorf("%s %s/%s: %w", scheme, key.ref.Group, key.ref.Token, err)
				}
				fmt.Fprintf(&out, "    {%q, %s},\n", key.name, resolved.cpp())
			}
			out.WriteString("};\n")
		}
		out.WriteString("struct Metric { const char* name; double value; };\n")
		for _, density := range []string{"regular", "compact"} {
			if err := writeMetrics(&out, language, density); err != nil {
				return "", err
			}
		}
		out.WriteString("}\n")
		return out.String(), nil
	}
}

func tokenValue(language design.Language, ref design.UseRef) (any, error) {
	for _, token := range language.Tokens {
		if token.Group == ref.Group && token.Name == ref.Token {
			return token.Value, nil
		}
	}
	return nil, fmt.Errorf("token %s/%s is undefined", ref.Group, ref.Token)
}

func (p palette) resolve(value any, active map[design.UseRef]bool) (color, error) {
	switch value := value.(type) {
	case design.UseRef:
		if active[value] {
			return color{}, fmt.Errorf("cyclic color reference %s/%s", value.Group, value.Token)
		}
		active[value] = true
		defer delete(active, value)
		token, err := tokenValue(p.language, value)
		if err != nil {
			return color{}, err
		}
		return p.resolve(token, active)
	case design.ColorScheme:
		if p.scheme == "dark" {
			return p.resolve(value.Dark, active)
		}
		return p.resolve(value.Light, active)
	case design.TranslucentColor:
		base, err := p.resolve(value.Color, active)
		if err != nil {
			return color{}, err
		}
		opacity, err := tokenValue(p.language, value.Opacity)
		if err != nil {
			return color{}, err
		}
		percent, ok := opacity.(design.Percent)
		if !ok || percent < 0 || percent > 100 {
			return color{}, fmt.Errorf("fade %s must be a percentage from 0 to 100", value.Opacity.Token)
		}
		base.alpha *= float64(percent) / 100
		return base, nil
	case design.AccentColor:
		return color{alpha: 1, accent: &value}, nil
	case design.OKLCHColor:
		return oklch(value), nil
	case design.RGB:
		return color{float64(value>>16&255) / 255, float64(value>>8&255) / 255, float64(value&255) / 255, 1, nil}, nil
	default:
		return color{}, fmt.Errorf("unsupported desktop color %T", value)
	}
}

func writeMetrics(out *strings.Builder, language design.Language, density string) error {
	factor, err := densityFactor(language, density)
	if err != nil {
		return err
	}
	keys := []struct {
		name string
		ref  design.UseRef
	}{
		{"unit", design.Use("unit", "px")},
		{"smallGap", design.Use("space", "sm")}, {"gap", design.Use("space", "md")},
		{"pageInset", design.Use("space", "lg")}, {"padding", design.Use("space", "xl")},
		{"fluidGap", design.Use("space", "fluid")},
		{"smallSize", design.Use("size", "sm")}, {"mediumSize", design.Use("size", "md")},
		{"largeSize", design.Use("size", "lg")}, {"maxWidth", design.Use("size", "xl")},
		{"fluidSize", design.Use("size", "fluid")}, {"blur", design.Use("size", "blur")},
		{"radius", design.Use("radius", "md")}, {"panelRadius", design.Use("radius", "lg")},
		{"thin", design.Use("lineSize", "thin")}, {"strong", design.Use("lineSize", "strong")},
		{"caption", design.Use("fontSize", "caption")}, {"weight", design.Use("fontWeight", "medium")},
		{"saturation", design.Use("saturation", "vivid")},
		{"fast", design.Use("duration", "fast")}, {"slow", design.Use("duration", "slow")},
	}
	fmt.Fprintf(out, "inline constexpr Metric %s[]{\n", density)
	for _, key := range keys {
		value, err := metric(language, key.ref, factor)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "    {%q, %g},\n", key.name, value)
	}
	out.WriteString("};\n")
	return nil
}

func densityFactor(language design.Language, name string) (float64, error) {
	if variant := language.Variant("density"); variant != nil {
		for _, option := range variant.Options {
			if option.Name == name {
				if value, ok := number(option.Value); ok && value > 0 {
					return value, nil
				}
				break
			}
		}
	}
	return 0, fmt.Errorf("density/%s must have a positive numeric value", name)
}

func metric(language design.Language, ref design.UseRef, density float64) (float64, error) {
	value, err := tokenValue(language, ref)
	if err != nil {
		return 0, err
	}
	switch value := value.(type) {
	case design.Length:
		if value.Unit == design.Pixels {
			return value.Value, nil
		}
		if value.Unit == design.ViewportWidth {
			return value.Value / 100, nil
		}
	case design.Seconds:
		return float64(value) * 1000, nil
	case design.Percent:
		return float64(value) / 100, nil
	case int, float64:
		numeric, _ := number(value)
		return numeric, nil
	case design.ScaleValue:
		if value.MultiplyBy == design.Use("unit", "px") {
			unit, err := tokenValue(language, value.MultiplyBy)
			if err != nil {
				return 0, err
			}
			if step, ok := number(unit); ok {
				if ref.Group != "space" && ref.Group != "fontSize" {
					density = 1
				}
				return value.Value * step * density, nil
			}
		}
	}
	return 0, fmt.Errorf("%s/%s has an unsupported metric value", ref.Group, ref.Token)
}

func number(value any) (float64, bool) {
	switch value := value.(type) {
	case int:
		return float64(value), true
	case float64:
		return value, true
	default:
		return 0, false
	}
}

func (c color) cpp() string {
	channel := func(value float64) int {
		return int(math.Round(255 * math.Max(0, math.Min(1, value))))
	}
	if a := c.accent; a != nil {
		return fmt.Sprintf("{0, 0, 0, %d, true, %g, %g, %g, %g, %t}",
			channel(c.alpha), a.HueOffset, float64(a.Saturation)/100, float64(a.Lightness)/100,
			a.LightnessFactor, a.UseUserLightness)
	}
	return fmt.Sprintf("{%d, %d, %d, %d, false, 0, 0, 0, 0, false}",
		channel(c.r), channel(c.g), channel(c.b), channel(c.alpha))
}

func oklch(value design.OKLCHColor) color {
	angle := value.Hue * math.Pi / 180
	l, a, b := value.Lightness/100, value.Chroma*math.Cos(angle), value.Chroma*math.Sin(angle)
	lmsL := math.Pow(l+.3963377774*a+.2158037573*b, 3)
	lmsM := math.Pow(l-.1055613458*a-.0638541728*b, 3)
	lmsS := math.Pow(l-.0894841775*a-1.291485548*b, 3)
	gamma := func(linear float64) float64 {
		if linear <= .0031308 {
			return 12.92 * linear
		}
		return 1.055*math.Pow(linear, 1/2.4) - .055
	}
	return color{
		gamma(4.0767416621*lmsL - 3.3077115913*lmsM + .2309699292*lmsS),
		gamma(-1.2684380046*lmsL + 2.6097574011*lmsM - .3413193965*lmsS),
		gamma(-.0041960863*lmsL - .7034186147*lmsM + 1.707614701*lmsS),
		1,
		nil,
	}
}
