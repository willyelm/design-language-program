package css

import (
	"fmt"
	"strings"

	"programable-design-language/design"
)

type tokenBlock struct {
	category  string
	modifiers []string
	body      string
}

// UtilityProperty returns the CSS property used by a token group's utility classes.
func UtilityProperty(group string) string {
	switch group {
	case "space":
		return "padding"
	case "radius":
		return "border-radius"
	case "lineSize":
		return "border-width"
	case "fgColor":
		return "color"
	case "bgColor":
		return "background-color"
	case "borderColor":
		return "border-color"
	case "elevation":
		return "box-shadow"
	case "fontFamily":
		return "font-family"
	case "fontSize":
		return "font-size"
	case "fontWeight":
		return "font-weight"
	case "leading":
		return "line-height"
	case "letterSpace":
		return "letter-spacing"
	default:
		return ""
	}
}

// Stylesheet renders the default theme and utility classes from the language.
func Stylesheet(lang design.Language) (string, error) {
	var out strings.Builder
	for _, token := range lang.Tokens {
		switch token.Group {
		case "color", "fgColor", "bgColor", "borderColor":
			fmt.Fprintf(&out, "@property %s {\n  syntax: \"<color>\";\n  inherits: true;\n  initial-value: transparent;\n}\n", cssName(token.Group, token.Name))
		}
	}
	out.WriteString(renderTheme("", defaultTheme(lang), lang))
	out.WriteByte('\n')

	modified := make(map[string][]string)
	for _, token := range lang.Tokens {
		property := UtilityProperty(token.Group)
		if property == "" {
			continue
		}
		name := token.Group + "-" + token.Name
		rule := fmt.Sprintf(".%s { %s: %s; }", name, property, cssVar(design.Use(token.Group, token.Name)))
		out.WriteString(rule + "\n")
		for _, modifier := range token.Modifiers {
			modified[modifier] = append(modified[modifier], rule)
		}
	}
	for _, modifier := range lang.Modifiers {
		out.WriteString(compileModifierRules(lang, modifier.Name, modified[modifier.Name], false))
	}
	return out.String(), nil
}

func compileToken(lang design.Language, rule tokenBlock) string {
	group := groupByName(lang.Tokens, rule.category)
	if group == nil {
		return ""
	}
	rules := make([]string, 0, len(group.tokens))
	for _, token := range group.tokens {
		if hasModifierSuffix(token.Name, selectorModifiers(lang)) {
			continue
		}
		rules = append(rules, strings.NewReplacer(
			"[name]", token.Name,
			"[token]", rule.category,
			"[var]", "var("+cssName(rule.category, token.Name)+")",
		).Replace(rule.body))
	}
	if len(rule.modifiers) == 0 {
		return strings.Join(rules, "\n") + "\n"
	}
	var out strings.Builder
	for _, modifier := range rule.modifiers {
		out.WriteString(compileModifierRules(lang, modifier, rules, true))
	}
	return out.String()
}

func parseTokenRule(header, body string) (tokenBlock, error) {
	fields := strings.Fields(header)
	if len(fields) < 2 || fields[0] != "@token" {
		return tokenBlock{}, fmt.Errorf("invalid @token header %q", header)
	}
	block := tokenBlock{category: fields[1], body: body}
	for i := 2; i < len(fields); i += 2 {
		if i+1 >= len(fields) || fields[i] != "@modifier" {
			return tokenBlock{}, fmt.Errorf("invalid @token directive in %q", header)
		}
		block.modifiers = append(block.modifiers, fields[i+1])
	}
	return block, nil
}

func selectorModifiers(lang design.Language) []design.ModifierValue {
	values := []design.ModifierValue{}
	for _, modifier := range lang.Modifiers {
		if resolved := lang.Modifier(modifier.Name); resolved != nil {
			for _, value := range resolved.Values {
				if value.Selector != "" {
					values = append(values, value)
				}
			}
		}
	}
	return values
}
