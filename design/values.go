package design

type LengthUnit uint8

const (
	Pixels LengthUnit = iota
	RootFont
	ViewportWidth
)

type Length struct {
	Value float64
	Unit  LengthUnit
}

func Px(value float64) Length  { return Length{value, Pixels} }
func Rem(value float64) Length { return Length{value, RootFont} }
func Vw(value float64) Length  { return Length{value, ViewportWidth} }

type Percent float64
type Seconds float64
type RGB uint32

type TranslucentColor struct {
	Color   any
	Opacity UseRef
}

func Opacity(color any, intensity string) TranslucentColor {
	return TranslucentColor{Color: color, Opacity: Use("fade", intensity)}
}

// AccentColor follows the user's hue selection, with fixed or user-controlled lightness.
type AccentColor struct {
	HueOffset        float64
	Saturation       Percent
	Lightness        Percent
	UseUserLightness bool
	LightnessFactor  float64
}

func Accent(hueOffset float64, saturation, lightness Percent) AccentColor {
	return AccentColor{HueOffset: hueOffset, Saturation: saturation, Lightness: lightness}
}

func (color AccentColor) WithUserLightness(factor float64) AccentColor {
	color.UseUserLightness = true
	color.LightnessFactor = factor
	return color
}

type FontStack []string

func (layer ShadowLayer) Inset() ShadowLayer {
	layer.IsInset = true
	return layer
}
