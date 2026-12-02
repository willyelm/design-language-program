# Programmable Design Language

A small portable design language with glass-controls demos in React, Qt Quick,
and Unreal Slate.

- `design/` contains the shared Go tokens and output transforms.
- `browser/` contains the React demo, npm package, and esbuild setup.
- `desktop/` contains the C++ and QML demo.
- `unreal/` contains the Slate demo.

## Design language

[design/language.go](design/language.go) defines the shared tokens, variants,
and optional modifiers. Primitive tokens define reusable values such as
swatches, spacing, and durations. Semantic tokens give those values roles such
as primary foreground or panel background. Variants select values for options
such as Light and Dark. Modifiers let transforms expand tokens for conditions
such as states and breakpoints.

Author tokens with the Go constructors in [design/tokens.go](design/tokens.go)
and [design/values.go](design/values.go).

```go
design.Color("white", design.Oklch(100, 0, 0))
design.Background("panel", design.ColorScheme{
    Light: design.Opacity(design.UseColor("white"), "medium"),
    Dark:  design.Opacity(design.UseColor("black"), "strong"),
})
```

The browser uses the [CSS](design/css) and [TypeScript](design/typescript)
transforms. The desktop demo uses the [C++ transform](design/cpp) to resolve
the same tokens to RGBA colors and logical-pixel metrics.

## Browser

Requires Go 1.24 or newer, Node.js with npm, and Make.

```sh
make install
make dev
```

`make dev browser` also starts the browser. Open http://127.0.0.1:8080. Try Dark or Compact to switch the generated scheme
and density rules. Play animates the backdrop, the arrow cycles the accent hue,
and the sliders adjust hue, lightness, and the type sample.

Save changes to `design/language.go` or other Go sources under `design/` to regenerate the
design CSS. The esbuild development server swaps the stylesheet in the browser
and preserves the current control settings. Edits to `browser/App.module.css`
also update in place when only the compiled stylesheet changes.

Use `make test` to run the TypeScript and Go checks. Use `make build` to write
production assets to `dist/`, and `make start` to serve that build.

The browser build generates two reusable files.

- `dist/tokens.css` provides the theme variables. Apply `data-theme="glass"`
  with a scheme and density to use them.
- `dist/tokens.d.ts` provides the matching TypeScript types. The React controls
  use its `SchemeToken` and `DensityToken` types.

The CSS Module applies the generated values to the component layout. React
supplies values that change when the user moves a slider.

## Desktop

Requires Go 1.24 or newer, Make, CMake 3.24 or newer, a C++17 compiler, and
Qt 6.5 or newer with Qt Quick and Qt Quick Controls.

```sh
make dev desktop
```

If CMake cannot find Qt, pass the path to your Qt kit with
`CMAKE_PREFIX_PATH=/path/to/qt-kit make dev desktop`.

The Qt window has the same controls as the browser demo. Play animates the
backdrop, Dark and Compact switch variants, the chevron cycles the hue, and
the Hue, Light, and Type sliders use the same ranges. C++ exposes the
Go-generated color recipes and metrics to native QML controls. Restart
`make dev desktop` after editing tokens. Use `make desktop` to build without
launching the preview.

For examples of Qt in industry, see the
[Koenigsegg SmartCluster](https://www.qt.io/development/koenigsegg-built-with-qt)
and [Panasonic Avionics in-flight entertainment](https://www.qt.io/development/panasonic-avionics-built-with-qt).

## Unreal Engine

The Slate demo uses the same Go-generated C++ header as Qt Quick. It has the
Play/Pause, Dark, Compact, and accent-cycle controls, plus the Hue, Light, and
Type sliders. The viewport and widget layout are authored in C++.

Install Unreal Engine 5.4 or newer and its compatible compiler toolchain.
From the repo root:

```sh
make dev unreal
```

The launcher finds Unreal in common install locations, builds the editor
target, and opens the preview in game mode on macOS or Linux. For a custom
installation, pass `UE_ROOT="/path/to/UE_5.x"`. Restart the preview after
editing tokens. Use `make unreal` to regenerate the theme header on its own.
