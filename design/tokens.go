package design

func makeToken(group, name string, value any) Token {
	return Token{
		Group: group,
		Name:  name,
		Value: value,
	}
}

func Color(name string, value any) Token {
	return makeToken("color", name, value)
}

func UseColor(name string) UseRef {
	return Use("color", name)
}

func Unit(name string, value any) Token {
	return makeToken("unit", name, value)
}

func Size(name string, value any) Token {
	return makeToken("size", name, value)
}

func Space(name string, value any) Token {
	token := makeToken("space", name, value)
	token.Variants = []string{"density"}
	token.Modifiers = []string{"breakpoint"}
	return token
}

func Fade(name string, value any) Token {
	return makeToken("fade", name, value)
}

func Radius(name string, value any) Token {
	return makeToken("radius", name, value)
}

func Level(name string, value any) Token {
	return makeToken("level", name, value)
}

func BorderSize(name string, value any) Token {
	return makeToken("lineSize", name, value)
}

func FontFamily(name string, value any) Token {
	return makeToken("fontFamily", name, value)
}

func FontSize(name string, value any) Token {
	token := makeToken("fontSize", name, value)
	token.Variants = []string{"density"}
	token.Modifiers = []string{"breakpoint"}
	return token
}

func Leading(name string, value any) Token {
	return makeToken("leading", name, value)
}

func LetterSpace(name string, value any) Token {
	return makeToken("letterSpace", name, value)
}

func Elevation(name string, shadow any) Token {
	return makeToken("elevation", name, shadow)
}

func Background(name string, color ColorScheme) Token {
	token := makeToken("bgColor", name, color)
	token.Variants = []string{"scheme"}
	token.Modifiers = []string{"state"}
	return token
}

func Foreground(name string, color ColorScheme) Token {
	token := makeToken("fgColor", name, color)
	token.Variants = []string{"scheme"}
	token.Modifiers = []string{"state"}
	return token
}

func Border(name string, color ColorScheme) Token {
	token := makeToken("borderColor", name, color)
	token.Variants = []string{"scheme"}
	token.Modifiers = []string{"state"}
	return token
}

func FontWeight(name string, value int) Token {
	return makeToken("fontWeight", name, value)
}

func Duration(name string, value Seconds) Token {
	return makeToken("duration", name, value)
}

func Saturation(name string, value Percent) Token {
	return makeToken("saturation", name, value)
}
