package design

var DesignLanguage = Language{
	Variants:  []Variant{Scheme(), Density()},
	Modifiers: []Modifier{State(), Breakpoint()},
	Tokens: []Token{
		// Primitive
		Unit("px", 4),
		Color("white", Oklch(100, 0, 0)),
		Color("black", Oklch(0, 0, 0)),

		Fade("subtle", Percent(16)),
		Fade("medium", Percent(32)),
		Fade("strong", Percent(48)),
		Fade("text", Percent(56)),
		Saturation("vivid", 170),

		Space("sm", Scale(2)),
		Space("md", Scale(4)),
		Space("lg", Scale(6)),
		Space("xl", Scale(8)),
		Space("fluid", Vw(3)),

		Size("sm", Px(22)),
		Size("md", Px(48)),
		Size("lg", Px(62)),
		Size("xl", Px(580)),
		Size("fluid", Vw(62)),
		Size("blur", Px(18)),

		Radius("md", Px(8)),
		Radius("lg", Px(32)),
		Radius("full", Px(999)),

		BorderSize("thin", Px(1)),
		BorderSize("strong", Px(2)),

		Duration("fast", 0.18),
		Duration("slow", 5),

		// Semantic
		Foreground("primary", ColorScheme{Light: UseColor("black"), Dark: UseColor("white")}),
		Background("panel", ColorScheme{
			Light: Opacity(UseColor("white"), "medium"),
			Dark:  Opacity(UseColor("black"), "strong"),
		}),
		Background("control", ColorScheme{
			Light: Opacity(UseColor("white"), "medium"),
			Dark:  Opacity(UseColor("white"), "subtle"),
		}),
		Background("controlHover", ColorScheme{
			Light: Opacity(UseColor("white"), "strong"),
			Dark:  Opacity(UseColor("white"), "medium"),
		}),
		Background("highlight", ColorScheme{
			Light: Opacity(UseColor("white"), "medium"),
			Dark:  Opacity(UseColor("white"), "subtle"),
		}),
		Background("recessed", ColorScheme{
			Light: Opacity(UseColor("black"), "subtle"),
			Dark:  Opacity(UseColor("white"), "subtle"),
		}),

		Color("accent", Accent(0, 60, 32)),
		Color("accentTint", Opacity(UseColor("accent"), "subtle")),
		Color("accentTintHover", Opacity(UseColor("accent"), "strong")),
		Color("onAccent", UseColor("white")),
		Color("muted", Opacity(Use("fgColor", "primary"), "text")),

		Background("canvas", ColorScheme{
			Light: Accent(0, 76, 0).WithUserLightness(1),
			Dark:  Accent(0, 55, 0).WithUserLightness(.43),
		}),
		Background("canvasUpper", ColorScheme{
			Light: Accent(58, 91, 72),
			Dark:  Accent(58, 70, 35),
		}),
		Background("canvasLower", ColorScheme{
			Light: Accent(-50, 86, 69),
			Dark:  Accent(-50, 77, 32),
		}),
		Color("accentDecorative", Accent(35, 80, 60)),
		Color("accentHighlight", Opacity(UseColor("white"), "strong")),
		Color("accentShade", Opacity(Accent(0, 80, 42), "strong")),

		Elevation("ambient", Shadow(
			Layer(0, 0, 45, Opacity(UseColor("white"), "strong")).Inset(),
			Layer(0, 40, 100, Opacity(RGB(0x120c53), "medium")),
		)),
		Elevation("floating", Shadow(
			Layer(0, 1, 1, Opacity(UseColor("white"), "strong")).Inset(),
			Layer(0, -1, 1, Use("bgColor", "highlight")).Inset(),
			Layer(0, 8, 24, Opacity(RGB(0x120c53), "subtle")),
			Layer(0, 30, 80, Opacity(RGB(0x120c53), "subtle")),
		)),
		Elevation("raised", Shadow(
			Layer(0, 1, 0, Use("bgColor", "highlight")).Inset(),
			Layer(0, 3, 9, Opacity(RGB(0x110b30), "subtle")),
		)),

		FontFamily("body", FontStack{"system-ui", "sans-serif"}),
		FontSize("caption", Px(12)),
		FontWeight("medium", 500),
	},
}
