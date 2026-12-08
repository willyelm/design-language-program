// Package css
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

const Formatter = "css"

type transform struct{ source string }

func Transform(source string) design.Transform { return transform{source}.Transform }
func (t transform) Transform(lang design.Language) (string, error) {
	return compile(lang, t.source)
}

func compile(lang design.Language, source string) (string, error) {
	parser := parsercss.NewParser(parse.NewInput(strings.NewReader(source)), false)
	var out strings.Builder
	for {
		grammar, _, data := parser.Next()
		switch grammar {
		case parsercss.ErrorGrammar:
			if err := parser.Err(); err != nil && err != io.EOF {
				return "", err
			}
			return out.String(), nil
		case parsercss.BeginAtRuleGrammar:
			header := strings.TrimSpace(string(data) + cssTokens(parser.Values()))
			body, err := readAtRuleBody(parser)
			if err != nil {
				return "", err
			}
			if compiled, ok, err := compileBlock(lang, header, body); err != nil {
				return "", err
			} else if ok {
				out.WriteString(compiled)
			} else {
				if strings.HasPrefix(header, "@layer") {
					body, err = compile(lang, body)
					if err != nil {
						return "", err
					}
				}
				out.WriteString(header + "{" + body + "}")
			}
		default:
			writeGrammar(&out, parser, grammar, data)
		}
	}
}

func compileBlock(lang design.Language, header, body string) (string, bool, error) {
	switch {
	case header == "@theme" || strings.HasPrefix(header, "@theme "):
		value, err := compileTheme(lang, header, body)
		return value, true, err
	case strings.HasPrefix(header, "@modifier "):
		rule, err := parseModifierRule(header, body)
		return compileModifier(lang, rule), err == nil, err
	case strings.HasPrefix(header, "@token "):
		rule, err := parseTokenRule(header, body)
		return compileToken(lang, rule), err == nil, err
	default:
		return "", false, nil
	}
}

func readAtRuleBody(parser *parsercss.Parser) (string, error) {
	var out strings.Builder
	for depth := 1; depth > 0; {
		grammar, _, data := parser.Next()
		switch grammar {
		case parsercss.ErrorGrammar:
			if err := parser.Err(); err != nil && err != io.EOF {
				return "", err
			}
			return "", fmt.Errorf("unterminated css block")
		case parsercss.BeginAtRuleGrammar:
			writeGrammar(&out, parser, grammar, data)
			depth++
		case parsercss.EndAtRuleGrammar:
			depth--
			if depth > 0 {
				out.WriteByte('}')
			}
		default:
			writeGrammar(&out, parser, grammar, data)
		}
	}
	return strings.TrimSpace(out.String()), nil
}

func writeGrammar(out *strings.Builder, parser *parsercss.Parser, grammar parsercss.GrammarType, data []byte) {
	switch grammar {
	case parsercss.AtRuleGrammar:
		out.Write(data)
		out.WriteString(cssTokens(parser.Values()))
		out.WriteByte(';')
	case parsercss.BeginAtRuleGrammar:
		out.Write(data)
		out.WriteString(cssTokens(parser.Values()))
		out.WriteByte('{')
	case parsercss.BeginRulesetGrammar:
		out.WriteString(cssTokens(parser.Values()))
		out.WriteByte('{')
	case parsercss.EndAtRuleGrammar, parsercss.EndRulesetGrammar:
		out.WriteByte('}')
	case parsercss.DeclarationGrammar, parsercss.CustomPropertyGrammar:
		out.Write(data)
		out.WriteByte(':')
		out.WriteString(cssTokens(parser.Values()))
		out.WriteByte(';')
	default:
		out.Write(data)
	}
}

func cssTokens(tokens []parsercss.Token) string {
	var out strings.Builder
	for _, token := range tokens {
		out.Write(token.Data)
	}
	return out.String()
}

func cssProperty(parts ...string) string {
	return "--" + strings.Join(parts, "-")
}

func cssName(group, token string) string { return cssProperty(group, token) }
func cssVariantName(name string) string  { return cssProperty(name) }
func cssVar(ref design.UseRef) string    { return "var(" + cssName(ref.Group, ref.Token) + ")" }

func cssFloat(value any) string {
	switch value := value.(type) {
	case int:
		return strconv.Itoa(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case string:
		return value
	case design.UseRef:
		return cssVar(value)
	default:
		return ""
	}
}

func cssValue(value any) string {
	switch value := value.(type) {
	case design.UseRef:
		return cssVar(value)
	case design.ColorScheme:
		return ""
	case design.ScaleValue:
		return "calc(" + cssValue(value.MultiplyBy) + " * " + strconv.FormatFloat(value.Value, 'f', -1, 64) + ")"
	case string:
		return value
	case float64:
		if value == 0 {
			return "0"
		}
		return strconv.FormatFloat(value, 'f', -1, 64)
	case int:
		if value == 0 {
			return "0"
		}
		return strconv.Itoa(value)
	case design.Length:
		switch value.Unit {
		case design.Pixels:
			return cssFloat(value.Value) + "px"
		case design.RootFont:
			return cssFloat(value.Value) + "rem"
		case design.ViewportWidth:
			return cssFloat(value.Value) + "vw"
		default:
			return ""
		}
	case design.Percent:
		return cssFloat(float64(value)) + "%"
	case design.Seconds:
		return cssFloat(float64(value)) + "s"
	case design.RGB:
		return fmt.Sprintf("#%06x", uint32(value))
	case design.TranslucentColor:
		return "color-mix(in oklch, " + cssValue(value.Color) + " " + cssValue(value.Opacity) + ", transparent)"
	case design.AccentColor:
		return accentColor(value)
	case design.FontStack:
		return strings.Join(value, ", ")
	case design.OKLCHColor:
		return "oklch(" + strconv.FormatFloat(value.Lightness, 'f', -1, 64) + "% " + strconv.FormatFloat(value.Chroma, 'f', -1, 64) + " " + strconv.FormatFloat(value.Hue, 'f', -1, 64) + ")"
	default:
		return ""
	}
}

func accentColor(color design.AccentColor) string {
	hue := "var(--accent)"
	if color.HueOffset > 0 {
		hue = "calc(" + hue + " + " + cssFloat(color.HueOffset) + ")"
	} else if color.HueOffset < 0 {
		hue = "calc(" + hue + " - " + cssFloat(-color.HueOffset) + ")"
	}
	lightness := cssValue(color.Lightness)
	if color.UseUserLightness {
		lightness = "var(--light)"
		if color.LightnessFactor != 1 {
			lightness = "calc(" + lightness + " * " + cssFloat(color.LightnessFactor) + ")"
		}
	}
	return "hsl(" + hue + " " + cssValue(color.Saturation) + " " + lightness + ")"
}
