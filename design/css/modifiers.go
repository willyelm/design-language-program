package css

import (
	"fmt"
	"regexp"
	"strings"

	"programable-design-language/design"
)

var classSelectorPattern = regexp.MustCompile(`\.([A-Za-z0-9_\\:-]+)`)

type ModifierCSS struct{ Prefix, Selector, Query string }
type modifierBlock struct{ name, body string }

func parseModifierRule(header, body string) (modifierBlock, error) {
	fields := strings.Fields(header)
	if len(fields) == 2 && fields[0] == "@modifier" {
		return modifierBlock{fields[1], body}, nil
	}
	return modifierBlock{}, fmt.Errorf("invalid @modifier header %q", header)
}

func compileModifier(lang design.Language, rule modifierBlock) string {
	return compileModifierRules(lang, rule.name, []string{rule.body})
}

func compileModifierRules(lang design.Language, name string, bodies []string) string {
	modifier := lang.Modifier(name)
	if modifier == nil {
		return ""
	}
	plain := []string{}
	queries := map[string][]string{}
	for _, body := range bodies {
		selectors, declarations, ok := splitRule(body)
		if !ok {
			continue
		}
		group := append([]string{}, selectors...)
		hasQuery := false
		for _, value := range modifier.Values {
			meta := cssModifier(value)
			if meta.Prefix == "" {
				continue
			}
			if meta.Query != "" {
				hasQuery = true
				queries[meta.Query] = append(queries[meta.Query], joinedRule(prefixedSelectors(selectors, meta.Prefix, ""), declarations))
				continue
			}
			group = append(group, prefixedSelectors(selectors, meta.Prefix, meta.Selector)...)
		}
		if len(group) > len(selectors) || hasQuery {
			plain = append(plain, joinedRule(group, declarations))
		}
	}
	var out strings.Builder
	for _, rule := range plain {
		out.WriteString(rule)
		out.WriteByte('\n')
	}
	for _, value := range modifier.Values {
		meta := cssModifier(value)
		if meta.Query != "" {
			if rules := queries[meta.Query]; len(rules) > 0 {
				out.WriteString("@container " + meta.Query + " {\n")
				out.WriteString(indentBlock(strings.Join(rules, "\n")))
				out.WriteString("}\n")
			}
		}
	}
	return out.String()
}

func splitRule(body string) ([]string, string, bool) {
	open, close := strings.IndexByte(body, '{'), strings.LastIndexByte(body, '}')
	if open < 0 || close <= open {
		return nil, "", false
	}
	selectors := strings.Split(strings.TrimSpace(body[:open]), ",")
	for i := range selectors {
		selectors[i] = strings.TrimSpace(selectors[i])
	}
	return selectors, strings.TrimSpace(body[open+1 : close]), true
}

func joinedRule(selectors []string, declarations string) string {
	if len(selectors) == 0 || declarations == "" {
		return ""
	}
	return strings.Join(selectors, ",") + "{" + declarations + "}"
}

func prefixedSelectors(selectors []string, prefix, suffix string) []string {
	out := make([]string, 0, len(selectors))
	for _, selector := range selectors {
		out = append(out, classSelectorPattern.ReplaceAllString(selector, "."+prefix+"$1"+suffix))
	}
	return out
}

func indentBlock(value string) string {
	lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = "  " + line
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func hasModifierSuffix(value string, modifiers []design.ModifierValue) bool {
	for _, modifier := range modifiers {
		if meta := cssModifier(modifier); meta.Selector != "" && strings.HasSuffix(value, strings.ToUpper(modifier.Name[:1])+modifier.Name[1:]) {
			return true
		}
	}
	return false
}

func cssModifier(value design.ModifierValue) ModifierCSS {
	return ModifierCSS{
		Prefix:   value.Prefix,
		Selector: value.Selector,
		Query:    value.Query,
	}
}
