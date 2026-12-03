package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"programable-design-language/design"
	"programable-design-language/design/cpp"
	"programable-design-language/design/css"
	"programable-design-language/design/typescript"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "build-desktop" {
		header, err := design.DesignLanguage.Compile(cpp.Transform())
		check(err)
		writeOutput("desktop/.build/theme.hpp", header)
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "build-swiftui" {
		theme, err := design.DesignLanguage.Compile(cpp.JSON)
		check(err)
		writeOutput("swiftui/Sources/DesignPreview/Resources/theme.json", theme)
		return
	}

	if len(os.Args) == 3 && os.Args[1] == "css" {
		source, err := os.ReadFile(os.Args[2])
		check(err)
		stylesheet, err := design.DesignLanguage.Compile(css.Transform(string(source)))
		check(err)
		os.Stdout.WriteString(stylesheet)
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "build" {
		language := design.DesignLanguage
		stylesheet, err := language.Compile(css.Transform("@theme glass {}"))
		check(err)
		declarations, err := language.Compile(typescript.Transform())
		check(err)
		check(os.MkdirAll("dist", 0755))
		check(os.WriteFile(filepath.Join("dist", "tokens.css"), []byte(stylesheet), 0644))
		check(os.WriteFile(filepath.Join("dist", "tokens.d.ts"), []byte(declarations), 0644))
		return
	}

	for _, asset := range []string{"index.html", "app.js", "app.css", "tokens.css"} {
		if _, err := os.Stat(filepath.Join("dist", asset)); err != nil {
			log.Fatalf("Cannot serve %s. Run make build before starting the server.", asset)
		}
	}
	log.Print("http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", http.FileServer(http.Dir("dist"))))
}

func writeOutput(path, contents string) {
	check(os.MkdirAll(filepath.Dir(path), 0755))
	check(os.WriteFile(path, []byte(contents), 0644))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
