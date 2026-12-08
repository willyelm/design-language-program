// Package typescript
package typescript

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"programable-design-language/design"
	"programable-design-language/design/css"
)

type transform struct{}

type tokenGroup struct {
	name   string
	tokens []design.Token
}

func Transform() design.Transform {
	return transform{}.Transform
}

// CSSModule exposes the stylesheet and class lookup to TypeScript.
func CSSModule(lang design.Language) (string, error) {
	var out strings.Builder
	out.WriteString("import classes from \"./design.module.css\";\nexport default classes;\n\n")
	out.WriteString("const prefixes = {\n")
	for _, group := range groupTokens(lang.Tokens) {
		if css.UtilityProperty(group.name) == "" {
			continue
		}
		fmt.Fprintf(&out, "  %q: {\n", group.name)
		for _, key := range modifierKeys(lang, group.tokens) {
			fmt.Fprintf(&out, "    %q: %q,\n", key.name, key.prefix)
		}
		out.WriteString("  },\n")
	}
	out.WriteString(`};

type UtilityProps = Partial<Pick<TokenValues, keyof typeof prefixes>>;
const groupPrefixes: Record<string, Record<string, string | undefined> | undefined> = prefixes;

export function tokenClasses(props: UtilityProps) {
  return Object.entries(props).flatMap(([group, value]) => {
    if (typeof value === "string") return [classes[group + "-" + value]];

    return Object.entries(value ?? {}).map(([key, token]) => {
      const prefix = groupPrefixes[group]?.[key];
      return prefix === undefined ? undefined : classes[prefix + group + "-" + token];
    });
  });
}
`)
	return out.String(), nil
}

type modifierKey struct {
	name, prefix string
	tokens       []design.Token
}

func modifierKeys(lang design.Language, tokens []design.Token) []modifierKey {
	var keys []modifierKey
	seen := make(map[string]bool)
	for _, modifier := range lang.Modifiers {
		var eligible []design.Token
		for _, token := range tokens {
			if slices.Contains(token.Modifiers, modifier.Name) {
				eligible = append(eligible, token)
			}
		}
		if len(eligible) == 0 {
			continue
		}
		if modifier.Default != "" && !seen[modifier.Default] {
			keys = append(keys, modifierKey{name: modifier.Default, tokens: tokens})
			seen[modifier.Default] = true
		}
		for _, value := range modifier.Values {
			if value.Prefix != "" && !seen[value.Name] {
				keys = append(keys, modifierKey{name: value.Name, prefix: value.Prefix, tokens: eligible})
				seen[value.Name] = true
			}
		}
	}
	return keys
}

func groupTokens(tokens []design.Token) []tokenGroup {
	groups, order := map[string]*tokenGroup{}, []string{}
	for _, token := range tokens {
		if groups[token.Group] == nil {
			groups[token.Group] = &tokenGroup{name: token.Group}
			order = append(order, token.Group)
		}
		groups[token.Group].tokens = append(groups[token.Group].tokens, token)
	}
	out := make([]tokenGroup, 0, len(order))
	for _, name := range order {
		out = append(out, *groups[name])
	}
	return out
}

func (transform) Transform(lang design.Language) (string, error) {
	var out strings.Builder
	out.WriteString("export {}\n\ndeclare global {\n")
	for _, variant := range lang.Variants {
		resolved := lang.Variant(variant.Name)
		if resolved == nil || len(resolved.Options) == 0 {
			continue
		}
		writeDoc(&out, resolved.Description, 0)
		out.WriteString("type " + tokenTypeName(resolved.Name) + "Token = " + quotedUnion(resolved.Options, 2) + ";\n")
	}
	groups := groupTokens(lang.Tokens)
	for _, group := range groups {
		if len(group.tokens) == 0 {
			continue
		}
		out.WriteString("type " + tokenTypeName(group.name) + " = " + quotedTokens(group.tokens, 2) + ";\n")
	}
	out.WriteString("type TokenValues = {\n")
	for _, group := range groups {
		fmt.Fprintf(&out, "  %q: %s", group.name, tokenTypeName(group.name))
		if keys := modifierKeys(lang, group.tokens); len(keys) > 0 {
			out.WriteString(" | {\n")
			for _, key := range keys {
				names := make([]string, 0, len(key.tokens))
				for _, token := range key.tokens {
					names = append(names, strconv.Quote(token.Name))
				}
				fmt.Fprintf(&out, "    %q?: %s;\n", key.name, strings.Join(names, " | "))
			}
			out.WriteString("  }")
		}
		out.WriteString(";\n")
	}
	out.WriteString("};\ntype TokenValue<K extends keyof TokenValues> = TokenValues[K];\n")
	modifierNames := []string{}
	for _, modifier := range lang.Modifiers {
		resolved := lang.Modifier(modifier.Name)
		if resolved == nil || len(resolved.Values) == 0 {
			continue
		}
		writeDoc(&out, resolved.Description, 0)
		typeName := tokenTypeName(resolved.Name)
		out.WriteString("type " + typeName + " = " + strings.Join(quoteModifiers(*resolved), " | ") + ";\n")
		modifierNames = append(modifierNames, typeName)
	}
	if len(modifierNames) > 0 {
		writeDoc(&out, "A scalar token value or a modifier map keyed by modifier values.", 0)
		out.WriteString("type Modifiers<K extends " + strings.Join(modifierNames, " | ") + ", T> = T | Partial<Record<K, T>>;\n")
	}
	out.WriteString("}\n")
	return out.String(), nil
}

func quotedUnion(values []design.VariantOption, indent int) string {
	if len(values) == 0 {
		return "never"
	}
	padding := strings.Repeat(" ", indent)
	var out strings.Builder
	out.WriteString("\n")
	for i, value := range values {
		writeDoc(&out, value.Description, indent)
		out.WriteString(padding)
		if i > 0 {
			out.WriteString("| ")
		}
		out.WriteString(strconv.Quote(value.Name))
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

func quotedTokens(values []design.Token, indent int) string {
	if len(values) == 0 {
		return "never"
	}
	padding := strings.Repeat(" ", indent)
	var out strings.Builder
	out.WriteString("\n")
	for i, token := range values {
		writeDoc(&out, token.Description, indent)
		out.WriteString(padding)
		if i > 0 {
			out.WriteString("| ")
		}
		out.WriteString(strconv.Quote(token.Name))
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

func quoteModifiers(modifier design.Modifier) []string {
	out := make([]string, 0, len(modifier.Values)+1)
	if modifier.Default != "" {
		out = append(out, strconv.Quote(modifier.Default))
	}
	for _, value := range modifier.Values {
		out = append(out, strconv.Quote(value.Name))
	}
	return out
}

func writeDoc(out *strings.Builder, description string, indent int) {
	description = strings.TrimSpace(description)
	if description == "" {
		return
	}
	padding := strings.Repeat(" ", indent)
	out.WriteString(padding + "/**\n")
	for line := range strings.SplitSeq(description, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out.WriteString(padding + " * " + line + "\n")
	}
	out.WriteString(padding + " */\n")
}

func tokenTypeName(value string) string {
	var out strings.Builder
	upper := true
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			if upper {
				out.WriteRune(char - 32)
			} else {
				out.WriteRune(char)
			}
			upper = false
		case char >= 'A' && char <= 'Z':
			out.WriteRune(char)
			upper = false
		case char >= '0' && char <= '9':
			out.WriteRune(char)
			upper = true
		default:
			upper = true
		}
	}
	return out.String()
}
