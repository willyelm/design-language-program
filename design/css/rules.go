package css

import (
	"slices"
	"strconv"

	"programable-design-language/design"
)

func variantAttribute(variant design.Variant) string {
	switch variant.Name {
	case "scheme", "density":
		return variant.Name
	default:
		return ""
	}
}

func variantDeclarations(variant design.Variant, option design.VariantOption) orderedVars {
	switch variant.Name {
	case "scheme":
		return orderedVars{{Name: "color-scheme", Value: option.Name}}
	case "density":
		return orderedVars{{Name: cssVariantName("density"), Value: cssFloat(option.Value)}}
	default:
		return nil
	}
}

func tokenVariantValue(token design.Token, variantName, optionName string) (any, bool) {
	switch value := token.Value.(type) {
	case design.ColorScheme:
		if variantName != "scheme" {
			return nil, false
		}
		switch optionName {
		case "light":
			return value.Light, true
		case "dark":
			return value.Dark, true
		}
	}
	return nil, false
}

func formatGroupValue(group tokenGroup, token design.Token, value any) (string, bool) {
	switch group.name {
	case "unit":
		var number float64
		switch value := value.(type) {
		case float64:
			number = value
		case int:
			number = float64(value)
		default:
			return "", false
		}
		if number == 0 {
			return "0", true
		}
		return strconv.FormatFloat(number, 'f', -1, 64) + token.Name, true
	case "space", "fontSize", "radius", "size", "level", "fade", "lineSize":
		switch value := value.(type) {
		case design.ScaleValue:
			result := "calc(" + cssValue(value.MultiplyBy) + " * " + strconv.FormatFloat(value.Value, 'f', -1, 64)
			if slices.Contains(group.variants, "density") {
				result += " * var(" + cssVariantName("density") + ")"
			}
			result += ")"
			return result, true
		case float64:
			if value == 0 {
				return "0", true
			}
			result := strconv.FormatFloat(value, 'f', -1, 64)
			if slices.Contains(group.variants, "density") {
				result = "calc(var(" + cssVariantName("density") + ") * " + result + ")"
			} else if group.name == "radius" || group.name == "lineSize" {
				result += "px"
			}
			return result, true
		}
		return "", false
	default:
		return "", false
	}
}
