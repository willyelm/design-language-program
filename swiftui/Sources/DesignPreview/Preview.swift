import SwiftUI

private struct Theme: Decodable {
    let colors: [String: [String: Recipe]]
    let metrics: [String: [String: Double]]

    static func load() throws -> Theme {
        guard let url = Bundle.module.url(forResource: "theme", withExtension: "json") else {
            throw CocoaError(.fileNoSuchFile)
        }
        return try JSONDecoder().decode(Theme.self, from: Data(contentsOf: url))
    }
}

private struct Recipe: Decodable {
    struct Accent: Decodable {
        let HueOffset, Saturation, Lightness, LightnessFactor: Double
        let UseUserLightness: Bool
    }

    let rgb: [Double]
    let opacity: Double
    let accent: Accent?

    func color(hue: Double, light: Double) -> Color {
        guard let accent else {
            return Color(red: rgb[0], green: rgb[1], blue: rgb[2], opacity: opacity)
        }
        let degrees = (hue + accent.HueOffset).truncatingRemainder(dividingBy: 360)
        let turn = (degrees + 360).truncatingRemainder(dividingBy: 360) / 30
        let l = min(1, max(0, (accent.UseUserLightness ? light * accent.LightnessFactor : accent.Lightness) / 100))
        let amplitude = min(1, max(0, accent.Saturation / 100)) * min(l, 1 - l)
        func channel(_ offset: Double) -> Double {
            let k = (offset + turn).truncatingRemainder(dividingBy: 12)
            return l - amplitude * max(-1, min(k - 3, 9 - k, 1))
        }
        return Color(red: channel(0), green: channel(8), blue: channel(4), opacity: opacity)
    }
}

@main
struct DesignPreview: App {
    var body: some Scene {
        WindowGroup("Programmable Design Language") {
            switch Result(catching: Theme.load) {
            case .success(let theme): GlassControls(theme: theme)
            case .failure(let error): Text("Could not load the design theme. \(error.localizedDescription)")
            }
        }
        .defaultSize(width: 840, height: 460)
    }
}

private struct GlassControls: View {
    let theme: Theme
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var dark = false
    @State private var compact = false
    @State private var playing = false
    @State private var travel = false
    @State private var hue = 248.0
    @State private var light = 55.0
    @State private var typeSize = 44.0

    private func color(_ key: String) -> Color {
        theme.colors[dark ? "dark" : "light"]?[key]?.color(hue: hue, light: light) ?? .clear
    }

    private func metric(_ key: String) -> Double {
        theme.metrics[compact ? "compact" : "regular"]?[key] ?? 0
    }

    var body: some View {
        GeometryReader { geometry in
            let size = min(geometry.size.width * metric("fluidSize"), metric("maxWidth"))
            ZStack {
                color("canvas").ignoresSafeArea()
                RadialGradient(colors: [color("canvasUpper"), .clear], center: UnitPoint(x: 0.8, y: 0.18),
                               startRadius: 0, endRadius: geometry.size.width * 0.48)
                RadialGradient(colors: [color("canvasLower"), .clear], center: UnitPoint(x: 0.2, y: 0.83),
                               startRadius: 0, endRadius: geometry.size.width * 0.52)
                Circle()
                    .fill(RadialGradient(colors: [color("orbHighlight"), color("orb")],
                                         center: .topLeading, startRadius: 0, endRadius: size))
                    .frame(width: size, height: size)
                    .scaleEffect(travel ? 0.84 : 1)
                    .position(x: geometry.size.width * 0.41 + size / 2 - (travel ? size * 0.35 : 0),
                              y: geometry.size.height * 0.30 + size / 2 - (travel ? size * 0.20 : 0))
                panel
                    .padding(metric("pageInset"))
            }
            .clipped()
        }
        .frame(minWidth: 340, minHeight: 360)
        .foregroundStyle(color("text"))
        .preferredColorScheme(dark ? .dark : .light)
        .tint(color("accent"))
    }

    private var panel: some View {
        VStack(spacing: metric("gap")) {
            HStack(spacing: metric("gap")) {
                Button(playing ? "Pause" : "Play", action: togglePlayback)
                    .buttonStyle(.borderedProminent)
                    .tint(color("accentTintHover"))
                Spacer()
                VStack(alignment: .leading, spacing: metric("smallGap")) {
                    Toggle("Dark", isOn: $dark)
                    Toggle("Compact", isOn: $compact)
                }.toggleStyle(.switch)
                Button {
                    hue = (hue + 55).truncatingRemainder(dividingBy: 360)
                } label: {
                    Image(systemName: "chevron.right")
                }
                .accessibilityLabel("Cycle accent color")
            }
            HStack(spacing: metric("gap")) {
                VStack(alignment: .leading, spacing: metric("smallGap")) {
                    slider("Hue", $hue, 0...359)
                    slider("Light", $light, 30...74)
                    slider("Type", $typeSize, 30...58)
                }
                Text("A")
                    .font(.system(size: typeSize))
                    .frame(width: metric("largeSize"), height: metric("largeSize"))
                    .background(color("control"), in: RoundedRectangle(cornerRadius: metric("radius")))
                    .accessibilityHidden(true)
            }
        }
        .font(.system(size: metric("caption"), weight: .medium))
        .padding(metric("padding"))
        .frame(maxWidth: metric("maxWidth"))
        .background(.ultraThinMaterial, in: panelShape)
        .background(color("panel"), in: panelShape)
        .overlay(panelShape.strokeBorder(color("highlight"), lineWidth: metric("thin")))
    }

    private var panelShape: RoundedRectangle {
        RoundedRectangle(cornerRadius: metric("panelRadius"))
    }

    private func slider(_ label: String, _ value: Binding<Double>, _ range: ClosedRange<Double>) -> some View {
        VStack(alignment: .leading, spacing: metric("smallGap") / 2) {
            Text(label)
            Slider(value: value, in: range, step: 1) { Text(label) }.labelsHidden()
        }
    }

    private func togglePlayback() {
        playing.toggle()
        if playing && !reduceMotion {
            withAnimation(.easeInOut(duration: metric("slow") / 1000).repeatForever(autoreverses: true)) {
                travel = true
            }
        } else {
            withAnimation(nil) { travel = false }
        }
    }
}
