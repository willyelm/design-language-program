package css

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/tdewolff/parse/v2"
	parsercss "github.com/tdewolff/parse/v2/css"
	"programable-design-language/design"
)

type Declaration struct{ Name, Value string }
type orderedVars []Declaration
type themeVars struct {
	root     orderedVars
	variants map[string]map[string]orderedVars
}

func compileTheme(lang design.Language, header, body string) (string, error) {
	name, err := themeName(header)
	if err != nil {
		return "", err
	}
	base := defaultTheme(lang)
	override, err := themeOverrides(lang, base, body)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(renderTheme(name, mergeTheme(base, override), lang)) + "\n", nil
}

func themeName(header string) (string, error) {
	fields := strings.Fields(header)
	if len(fields) == 2 && fields[0] == "@theme" {
		return fields[1], nil
	}
	// An unnamed theme is the page's own: it applies at the root.
	if len(fields) == 1 && fields[0] == "@theme" {
		return "", nil
	}
	return "", fmt.Errorf("invalid @theme header %q", header)
}

func defaultTheme(lang design.Language) themeVars {
	vars := themeVars{variants: map[string]map[string]orderedVars{}}
	for _, group := range groupTokens(lang.Tokens) {
		for _, token := range group.tokens {
			name := cssName(group.name, token.Name)
			resolved := false
			for _, variantName := range group.variants {
				variant := lang.Variant(variantName)
				if variant == nil {
					continue
				}
				if variantAttribute(*variant) == "" {
					continue
				}
				for _, option := range variant.Options {
					if value, ok := tokenVariantValue(token, variant.Name, option.Name); ok {
						appendVariantVar(&vars, variant.Name, option.Name, Declaration{name, formatValue(group, token, value)})
						resolved = true
					}
				}
			}
			if !resolved {
				vars.root = append(vars.root, Declaration{name, formatValue(group, token, token.Value)})
			}
		}
	}
	for _, entry := range lang.Variants {
		variant := lang.Variant(entry.Name)
		if variant == nil {
			continue
		}
		if variantAttribute(*variant) == "" {
			continue
		}
		for _, option := range variant.Options {
			appendVariantBlock(&vars, variant.Name, option.Name, variantDeclarations(*variant, option))
		}
	}
	return vars
}

func themeOverrides(lang design.Language, defaults themeVars, body string) (themeVars, error) {
	vars := themeVars{variants: map[string]map[string]orderedVars{}}
	parser := parsercss.NewParser(parse.NewInput(strings.NewReader(":root{"+body+"}")), false)
	for {
		grammar, _, data := parser.Next()
		switch grammar {
		case parsercss.ErrorGrammar:
			if err := parser.Err(); err != nil && err != io.EOF {
				return vars, err
			}
			return vars, nil
		case parsercss.DeclarationGrammar, parsercss.CustomPropertyGrammar:
			applyThemeOverride(&vars, defaults, lang, string(data), cssTokens(parser.Values()))
		}
	}
}

func applyThemeOverride(vars *themeVars, defaults themeVars, lang design.Language, prop, value string) {
	prop, value = strings.TrimSpace(prop), strings.TrimSpace(value)
	if prop == "" || value == "" {
		return
	}
	for _, entry := range lang.Variants {
		variant := lang.Variant(entry.Name)
		if variant == nil {
			continue
		}
		if variantAttribute(*variant) == "" {
			continue
		}
		values, ok := parseVariantOverride(value, variant.Options)
		if !ok {
			continue
		}
		for _, option := range variant.Options {
			appendVariantVar(vars, variant.Name, option.Name, Declaration{
				prop, replaceDefault(values[option.Name], getVar(defaults.variants[variant.Name][option.Name], prop, getVar(defaults.root, prop, ""))),
			})
		}
		return
	}
	vars.root = append(vars.root, Declaration{prop, replaceDefault(value, getVar(defaults.root, prop, ""))})
}

func renderTheme(name string, vars themeVars, lang design.Language) string {
	// An unnamed theme applies to the whole page, so variants match any
	// element. A named theme scopes everything under data-theme.
	root, scope := ":root", ""
	if name != "" {
		root = `[data-theme="` + name + `"]`
		scope = root + " "
	}
	var out strings.Builder
	out.WriteString("@layer tokens {\n")
	out.WriteString(cssBlock(root, vars.root))
	// Rules built from other variables recompute wherever a variant is set,
	// so a nested data-density or data-scheme picks up its own values.
	nested := []string{}
	for _, entry := range lang.Variants {
		if variant := lang.Variant(entry.Name); variant != nil && variantAttribute(*variant) != "" {
			nested = append(nested, scope+`[data-`+variantAttribute(*variant)+`]`)
		}
	}
	derived := orderedVars{}
	for _, item := range vars.root {
		if strings.Contains(item.Value, "var(") {
			derived = append(derived, item)
		}
	}
	if len(nested) > 0 {
		out.WriteString(cssBlock(strings.Join(nested, ", "), derived))
	}
	for _, entry := range lang.Variants {
		variant := lang.Variant(entry.Name)
		if variant == nil {
			continue
		}
		attribute := variantAttribute(*variant)
		if attribute == "" {
			continue
		}
		for _, option := range variant.Options {
			selector := `[data-` + attribute + `="` + option.Name + `"]`
			if name != "" {
				selector = root + selector + ", " + scope + selector
			}
			out.WriteString(cssBlock(selector, vars.variants[variant.Name][option.Name]))
		}
	}
	out.WriteString("}\n")
	return out.String()
}

func cssBlock(selector string, vars orderedVars) string {
	if len(vars) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString(selector + " {\n")
	for _, item := range vars {
		out.WriteString("  " + item.Name + ": " + item.Value + ";\n")
	}
	out.WriteString("}\n")
	return out.String()
}

func formatValue(group tokenGroup, token design.Token, value any) string {
	if formatted, ok := formatGroupValue(group, token, value); ok {
		return formatted
	}
	switch value := value.(type) {
	case design.ShadowValue:
		return shadowString(value)
	default:
		return cssValue(value)
	}
}

func shadowString(shadow design.ShadowValue) string {
	if len(shadow.Layers) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(shadow.Layers))
	for _, layer := range shadow.Layers {
		part := []string{}
		if layer.IsInset {
			part = append(part, "inset")
		}
		part = append(part, shadowLength(layer.X), shadowLength(layer.Y), shadowLength(layer.Blur))
		if layer.Spread != 0 {
			part = append(part, shadowLength(layer.Spread))
		}
		if layer.Color != nil {
			part = append(part, cssValue(layer.Color))
		}
		parts = append(parts, strings.Join(part, " "))
	}
	return strings.Join(parts, ", ")
}

func shadowLength(value float64) string {
	if value == 0 {
		return "0"
	}
	return strconv.FormatFloat(value, 'f', -1, 64) + "px"
}

func mergeTheme(base, override themeVars) themeVars {
	out := themeVars{root: mergeVars(base.root, override.root), variants: map[string]map[string]orderedVars{}}
	for name, blocks := range base.variants {
		if out.variants[name] == nil {
			out.variants[name] = map[string]orderedVars{}
		}
		for value, vars := range blocks {
			out.variants[name][value] = mergeVars(vars, override.variants[name][value])
		}
	}
	for name, blocks := range override.variants {
		if out.variants[name] == nil {
			out.variants[name] = map[string]orderedVars{}
		}
		for value, vars := range blocks {
			if _, ok := out.variants[name][value]; !ok {
				out.variants[name][value] = mergeVars(nil, vars)
			}
		}
	}
	return out
}

func mergeVars(base, override orderedVars) orderedVars {
	if len(override) == 0 {
		return base
	}
	out, index := append(orderedVars{}, base...), map[string]int{}
	for i, item := range out {
		index[item.Name] = i
	}
	for _, item := range override {
		if i, ok := index[item.Name]; ok {
			out[i].Value = item.Value
		} else {
			out = append(out, item)
		}
	}
	return out
}

func getVar(vars orderedVars, key, fallback string) string {
	for _, item := range vars {
		if item.Name == key {
			return item.Value
		}
	}
	return fallback
}

func appendVariantBlock(vars *themeVars, variantName, valueName string, block orderedVars) {
	if vars.variants[variantName] == nil {
		vars.variants[variantName] = map[string]orderedVars{}
	}
	vars.variants[variantName][valueName] = append(vars.variants[variantName][valueName], block...)
}

func appendVariantVar(vars *themeVars, variantName, valueName string, item Declaration) {
	appendVariantBlock(vars, variantName, valueName, orderedVars{item})
}

func replaceDefault(value, fallback string) string {
	if fallback == "" {
		return value
	}
	return strings.ReplaceAll(value, "default", fallback)
}

func parseVariantOverride(value string, options []design.VariantOption) (map[string]string, bool) {
	parts := splitTopLevel(value)
	if len(parts) != len(options) {
		return nil, false
	}
	out := map[string]string{}
	for _, part := range parts {
		part, matched := strings.TrimSpace(part), false
		for _, option := range options {
			prefix := option.Name + " "
			if strings.HasPrefix(part, prefix) {
				out[option.Name], matched = strings.TrimSpace(strings.TrimPrefix(part, prefix)), true
				break
			}
		}
		if !matched {
			return nil, false
		}
	}
	return out, true
}

func splitTopLevel(value string) []string {
	parts, start, depth, quote := []string{}, 0, 0, byte(0)
	for i := 0; i < len(value); i++ {
		switch char := value[i]; {
		case quote != 0:
			if char == quote && (i == 0 || value[i-1] != '\\') {
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		case char == '(':
			depth++
		case char == ')':
			if depth > 0 {
				depth--
			}
		case char == ',' && depth == 0:
			parts, start = append(parts, strings.TrimSpace(value[start:i])), i+1
		}
	}
	return append(parts, strings.TrimSpace(value[start:]))
}
