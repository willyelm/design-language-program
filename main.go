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
	if len(os.Args) == 2 && (os.Args[1] == "build-desktop" || os.Args[1] == "build-unreal") {
		dir := "desktop/.build"
		if os.Args[1] == "build-unreal" {
			dir = "unreal/Source/DesignPreview/Private"
		}
		header, err := design.DesignLanguage.Compile(cpp.Transform())
		check(err)
		check(os.MkdirAll(dir, 0755))
		check(os.WriteFile(filepath.Join(dir, "theme.hpp"), []byte(header), 0644))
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

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
