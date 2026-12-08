import { execFile } from "node:child_process";
import { copyFile, readdir, readFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { promisify } from "node:util";
import { build, context, type Plugin } from "esbuild";

const run = promisify(execFile);
const designModule = resolve("dist/design.ts");

const designCSS: Plugin = {
  name: "design-css",
  setup(build) {
    build.onResolve({ filter: /^design-language$/ }, () => ({
      path: designModule,
      namespace: "design-language",
    }));

    build.onResolve({ filter: /^\.\/design\.module\.css$/, namespace: "design-language" }, (args) => ({
      path: resolve(args.resolveDir, args.path),
      namespace: "design-css",
    }));

    build.onLoad({ filter: /.*/, namespace: "design-css" }, async ({ path }) => ({
      contents: await readFile(path),
      loader: "local-css",
    }));

    build.onLoad({ filter: /.*/, namespace: "design-language" }, async ({ path }) => {
      const watchFiles = ["go.mod", "go.sum"].map((file) => resolve(file));
      const watchDirs = [resolve(".")];

      async function trackGoSources(directory: string, recursive: boolean) {
        for (const entry of await readdir(directory, { withFileTypes: true })) {
          const path = resolve(directory, entry.name);
          if (entry.isDirectory() && recursive) {
            watchDirs.push(path);
            await trackGoSources(path, true);
          } else if (entry.isFile() && entry.name.endsWith(".go")) {
            watchFiles.push(path);
          }
        }
      }

      const design = resolve("design");
      watchDirs.push(design);
      try {
        await trackGoSources(".", false);
        await trackGoSources(design, true);
        await run("go", ["run", ".", "build"]);
        const contents = await readFile(path);
        return { contents, loader: "ts", resolveDir: dirname(path), watchFiles, watchDirs };
      } catch (error) {
        const stderr = error instanceof Error && "stderr" in error && typeof error.stderr === "string"
          ? error.stderr.trim()
          : "";
        return {
          errors: [{ text: stderr || String(error) }],
          watchFiles,
          watchDirs,
        };
      }
    });
  },
};

function reloadStyles() {
  const pendingStylesheets = new WeakMap<HTMLLinkElement, HTMLLinkElement>();
  new EventSource("/esbuild").addEventListener("change", (event) => {
    const { added, removed, updated }: Record<"added" | "removed" | "updated", string[]> = JSON.parse(event.data);
    if (added.length || removed.length || updated.some((path) => !path.endsWith(".css"))) {
      location.reload();
      return;
    }

    for (const link of document.querySelectorAll<HTMLLinkElement>('link[rel="stylesheet"]:not([data-reloading])')) {
      const url = new URL(link.href);
      if (url.origin !== location.origin || !updated.includes(url.pathname)) continue;

      // Keep the old stylesheet active until its replacement finishes loading.
      pendingStylesheets.get(link)?.remove();
      const replacement = link.cloneNode() as HTMLLinkElement;
      pendingStylesheets.set(link, replacement);
      replacement.dataset.reloading = "";
      url.searchParams.set("reload", String(performance.now()));
      replacement.href = url.href;
      replacement.onload = () => {
        if (pendingStylesheets.get(link) !== replacement) return;
        delete replacement.dataset.reloading;
        link.remove();
      };
      replacement.onerror = () => replacement.remove();
      link.after(replacement);
    }
  });
}

const options = {
  entryPoints: { app: "react/main.tsx" },
  bundle: true,
  alias: { "design-language": designModule },
};

if (process.argv[2] === "--dev") {
  const server = await context({
    ...options,
    outdir: "react",
    write: false,
    plugins: [designCSS],
    footer: { js: `(${reloadStyles})()` },
  });

  try {
    await server.watch();
    const { port } = await server.serve({ host: "127.0.0.1", port: 8080, servedir: "react" });
    console.log(`http://127.0.0.1:${port}`);
  } catch (error) {
    await server.dispose();
    throw error;
  }
} else {
  await Promise.all([
    build({ ...options, minify: true, outfile: "dist/app.js" }),
    copyFile("react/index.html", "dist/index.html"),
  ]);
}
