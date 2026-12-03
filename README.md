# Programmable Design Language

One Go design language drives the same glass controls across the browser, Qt
Quick, and SwiftUI.

## Run a demo

All targets require Go 1.24+ and Make. Run commands from the repo root.

| Demo            | Command            | Requirements                                                                         |
| --------------- | ------------------ | ------------------------------------------------------------------------------------ |
| Browser         | `make dev`         | Node.js and npm. Run `make install` first, then open http://127.0.0.1:8080.          |
| Qt Quick        | `make dev desktop` | CMake 3.24+, a C++17 compiler, and Qt 6.5+ with Quick and Quick Controls.            |
| SwiftUI         | `make dev swiftui` | macOS 13+ and Xcode.                                                                 |

Use `make build` for the browser production build. For build-only native
commands, omit `dev`. Run `make test` for the Go and TypeScript checks.

## Edit the theme

[design/language.go](design/language.go) defines the colors, spacing,
typography, and effects, along with Light/Dark and Regular/Compact variants. The
browser uses generated CSS and TypeScript declarations. Qt uses a generated C++
header. SwiftUI uses a generated JSON theme.

Browser styles update when you save a Go token. Restart the native demos to pick
up changes.
