# Programmable Design Language

A design language can be a program. Write the decisions behind an interface as
rules in Go, then compile them into the formats each platform understands. This
repo explores that idea with the same glass-controls demo in React, Qt Quick,
and SwiftUI.

The companion essay,
[Design Languages as Programs](https://willmedina.com/log/design-languages-as-programs),
explains the motivation and walks through the spacing, color, and contrast
examples.

## Where the rules live

[design/language.go](design/language.go) defines primitive values, semantic
roles, and the variants that change them. For example, a spacing token can
express its relationship to a base unit and the active density:

```go
Unit("px", 4),
Space("md", Scale(4)),
```

The medium space resolves to 16px at Regular density and 12px at Compact
density. A semantic color such as the panel background can similarly select a
different recipe in Light and Dark. The browser compiler translates responsive
modifiers into container queries, so the panel can pick its inset based on
available space.

Build from the repo root with **Go 1.24 or newer** and **Make**. Go runs the
design compiler, and Make invokes the compiler and the demo's build tools.

| Demo                | Generated output                                  | Command            | Additional requirements                                                     |
| ------------------- | ------------------------------------------------- | ------------------ | --------------------------------------------------------------------------- |
| [React](react/)     | CSS variables, utility classes, and TypeScript | `make dev react`   | Node.js 22.18+ and npm. Run `make install` first, then open http://127.0.0.1:8080. |
| [Qt Quick](qt/)     | C++ theme header                                  | `make dev qt`      | CMake 3.24+, a C++17 compiler, and Qt 6.5+ with Quick and Quick Controls.   |
| [SwiftUI](swiftui/) | JSON theme                                        | `make dev swiftui` | macOS 13+ and Xcode.                                                        |

Each app owns its layout and interactions. The shared program supplies the
values and rules those apps use. The browser keeps derived values live in CSS.
The native demos read generated theme data and resolve the live hue and
lightness inputs in their own code.

## Try a change

`make dev` defaults to React. Toggle **Compact** to see density change the
spacing, or move **Hue** to see the accent and backdrop change together.

Edit a rule in [design/language.go](design/language.go). The browser updates its
stylesheet on save. Restart the native demos to regenerate their themes. Use
`make build` for the browser production build, or omit `dev` from a native
command to build without launching.

Run `make test` for the Go and TypeScript checks.

## Further reading

- [Beyond Components and Design Tokens](https://willmedina.com/log/beyond-components)
- [Engineering with Machines](https://willmedina.com/log/engineering-with-machines)
