// Package design
package design

type Language struct {
	Variants  []Variant
	Modifiers []Modifier
	Tokens    []Token
}

type Transform func(Language) (string, error)

func (lang Language) Compile(transform Transform) (string, error) {
	return transform(lang)
}

func (lang Language) Variant(name string) *Variant {
	for i := range lang.Variants {
		if lang.Variants[i].Name == name {
			return &lang.Variants[i]
		}
	}
	return nil
}

func (lang Language) Modifier(name string) *Modifier {
	for i := range lang.Modifiers {
		if lang.Modifiers[i].Name == name {
			return &lang.Modifiers[i]
		}
	}
	return nil
}

type OKLCHColor struct {
	Lightness float64
	Chroma    float64
	Hue       float64
}

type UseRef struct {
	Group string
	Token string
}

type ScaleValue struct {
	Value      float64
	MultiplyBy UseRef
}

func (s ScaleValue) WithUnit(unit UseRef) ScaleValue {
	s.MultiplyBy = unit
	return s
}

type ColorScheme struct {
	Light any
	Dark  any
}

type ShadowValue struct {
	Layers []ShadowLayer
}

type ShadowLayer struct {
	IsInset bool
	X       float64
	Y       float64
	Blur    float64
	Spread  float64
	Color   any
}

type Variant struct {
	Name        string
	Description string
	Options     []VariantOption
}

type VariantOption struct {
	Name        string
	Description string
	Value       any
}

type Modifier struct {
	Name        string
	Description string
	Default     string
	Values      []ModifierValue
}

type ModifierValue struct {
	Name        string
	Description string
	Prefix      string
	Selector    string
	Query       string
}

type Token struct {
	Group       string
	Name        string
	Description string
	Value       any
	Variants    []string
	Modifiers   []string
}

func (t Token) Describe(text string) Token {
	t.Description = text
	return t
}

func Scheme() Variant {
	return Variant{
		Name:        "scheme",
		Description: "Light and dark color scheme",
		Options: []VariantOption{
			{Name: "light", Description: "Light color scheme"},
			{Name: "dark", Description: "Dark color scheme"},
		},
	}
}

func Density() Variant {
	return Variant{
		Name:        "density",
		Description: "Spatial density levels",
		Options: []VariantOption{
			{Name: "compact", Description: "Reduced spacing density", Value: 0.75},
			{Name: "regular", Description: "Default spacing density", Value: 1.0},
		},
	}
}

func State() Modifier {
	return Modifier{
		Name:        "state",
		Description: "Pseudo-class states",
		Default:     "normal",
		Values: []ModifierValue{
			{Name: "hover", Description: "Hover state", Prefix: "h_", Selector: ":hover"},
			{Name: "active", Description: "Active state", Prefix: "a_", Selector: ":active"},
			{Name: "disabled", Description: "Disabled state", Prefix: "d_", Selector: ":disabled"},
			{Name: "focus", Description: "Focus state", Prefix: "f_", Selector: ":focus"},
		},
	}
}

func Breakpoint() Modifier {
	return Modifier{
		Name:        "breakpoint",
		Description: "Responsive breakpoints",
		Default:     "small",
		Values: []ModifierValue{
			{Name: "medium", Description: "Medium screens", Prefix: "m_", Query: "(min-width: 768px)"},
			{Name: "large", Description: "Large screens", Prefix: "l_", Query: "(min-width: 1024px)"},
			{Name: "xlarge", Description: "Extra large screens", Prefix: "x_", Query: "(min-width: 1280px)"},
		},
	}
}

func Shadow(layers ...ShadowLayer) ShadowValue {
	return ShadowValue{Layers: layers}
}

func Layer(x, y, blur float64, color any) ShadowLayer {
	return ShadowLayer{X: x, Y: y, Blur: blur, Color: color}
}

func Oklch(lightness, chroma, hue float64) OKLCHColor {
	return OKLCHColor{Lightness: lightness, Chroma: chroma, Hue: hue}
}

func Use(group, token string) UseRef {
	return UseRef{Group: group, Token: token}
}

func Scale(value float64) ScaleValue {
	return ScaleValue{
		Value:      value,
		MultiplyBy: Use("unit", "px"),
	}
}
