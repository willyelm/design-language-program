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
		out.WriteString(compileModifierRules(lang, modifier, rules))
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
				if cssModifier(value).Selector != "" {
					values = append(values, value)
				}
			}
		}
	}
	return values
}
