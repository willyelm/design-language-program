.PHONY: install build dev start test browser desktop dev-desktop

ifeq ($(shell uname -s),Darwin)
SDKROOT ?= $(shell xcrun --sdk macosx --show-sdk-path)
DESKTOP_CMAKE_FLAGS = -DCMAKE_OSX_SYSROOT="$(SDKROOT)"
endif

install:
	npm --prefix browser ci

build:
	npm --prefix browser run build

ifeq ($(filter swiftui,$(MAKECMDGOALS)),swiftui)
dev: dev-swiftui
else ifeq ($(filter desktop,$(MAKECMDGOALS)),desktop)
dev: dev-desktop
else
dev: browser
endif

browser:
	npm --prefix browser run dev

dev-desktop: desktop
	./desktop/.build/instruments

start:
	npm --prefix browser start

test:
	npm --prefix browser run typecheck
	go test ./...

desktop:
	go run . build-desktop
	@cache=desktop/.build/CMakeCache.txt; fresh=; \
	if [ -f "$$cache" ]; then \
		source=$$(sed -n 's/^CMAKE_HOME_DIRECTORY:INTERNAL=//p' "$$cache"); \
		build=$$(sed -n 's/^CMAKE_CACHEFILE_DIR:INTERNAL=//p' "$$cache"); \
		if ! [ "$$source" -ef desktop ] || ! [ "$$build" -ef desktop/.build ]; then \
			echo "Refreshing CMake cache after workspace move"; \
			fresh=--fresh; \
		fi; \
	fi; \
	cmake $$fresh -S desktop -B desktop/.build $(DESKTOP_CMAKE_FLAGS)
	cmake --build desktop/.build

swiftui:
	go run . build-swiftui
	swift build --package-path swiftui

dev-swiftui: swiftui
	./swiftui/.build/debug/DesignPreview
