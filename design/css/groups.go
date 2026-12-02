package css

import "programable-design-language/design"

type tokenGroup struct {
	name      string
	variants  []string
	modifiers []string
	tokens    []design.Token
}

func groupTokens(tokens []design.Token) []tokenGroup {
	groups, order := map[string]*tokenGroup{}, []string{}
	for _, token := range tokens {
		if groups[token.Group] == nil {
			groups[token.Group] = &tokenGroup{
				name:      token.Group,
				variants:  append([]string{}, token.Variants...),
				modifiers: append([]string{}, token.Modifiers...),
			}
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

func groupByName(tokens []design.Token, name string) *tokenGroup {
	for _, group := range groupTokens(tokens) {
		if group.name == name {
			return &group
		}
	}
	return nil
}
