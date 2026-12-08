.PHONY: install build dev start test react qt swiftui dev-qt dev-swiftui

DEV_TARGETS := $(filter qt swiftui,$(MAKECMDGOALS))

install:
	npm --prefix react ci

build:
	npm --prefix react run build

dev: $(if $(DEV_TARGETS),$(addprefix dev-,$(DEV_TARGETS)),react)

start:
	npm --prefix react start

test:
	npm --prefix react run typecheck
	go test ./...

react:
	npm --prefix react run dev

qt:
	go run . build-qt
	sh qt/build.sh

dev-qt: qt
	./qt/.build/instruments

swiftui:
	go run . build-swiftui
	swift build --package-path swiftui

dev-swiftui: swiftui
	./swiftui/.build/debug/DesignPreview
