package cpp

import (
	"encoding/json"
	"math"

	"programable-design-language/design"
)

type colorRecipe struct {
	RGB     [3]float64          `json:"rgb"`
	Opacity float64             `json:"opacity"`
	Accent  *design.AccentColor `json:"accent,omitempty"`
}

// JSON exports the same resolved theme data for the SwiftUI app.
func JSON(language design.Language) (string, error) {
	colors := make(map[string]map[string]colorRecipe)
	metrics := make(map[string]map[string]float64)
	for _, scheme := range []string{"light", "dark"} {
		colors[scheme] = make(map[string]colorRecipe)
		p := palette{language: language, scheme: scheme}
		for _, key := range colorKeys {
			c, err := p.resolve(key.ref, map[design.UseRef]bool{})
			if err != nil {
				return "", err
			}
			clamp := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }
			colors[scheme][key.name] = colorRecipe{[3]float64{clamp(c.r), clamp(c.g), clamp(c.b)}, c.alpha, c.accent}
		}
	}
	for _, density := range []string{"regular", "compact"} {
		factor, err := densityFactor(language, density)
		if err != nil {
			return "", err
		}
		metrics[density] = make(map[string]float64)
		for _, key := range metricKeys {
			value, err := metric(language, key.ref, factor)
			if err != nil {
				return "", err
			}
			metrics[density][key.name] = value
		}
	}
	data, err := json.MarshalIndent(struct {
		Colors  map[string]map[string]colorRecipe `json:"colors"`
		Metrics map[string]map[string]float64     `json:"metrics"`
	}{colors, metrics}, "", "  ")
	return string(data) + "\n", err
}
