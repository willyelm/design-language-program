.PHONY: install build dev start test browser desktop swiftui dev-desktop dev-swiftui

DEV_TARGETS := $(filter desktop swiftui,$(MAKECMDGOALS))

install:
	npm --prefix browser ci

build:
	npm --prefix browser run build

dev: $(if $(DEV_TARGETS),$(addprefix dev-,$(DEV_TARGETS)),browser)

start:
	npm --prefix browser start

test:
	npm --prefix browser run typecheck
	go test ./...

browser:
	npm --prefix browser run dev

desktop:
	go run . build-desktop
	sh desktop/build.sh

dev-desktop: desktop
	./desktop/.build/instruments

swiftui:
	go run . build-swiftui
	swift build --package-path swiftui

dev-swiftui: swiftui
	./swiftui/.build/debug/DesignPreview
