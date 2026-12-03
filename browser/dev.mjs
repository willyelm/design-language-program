import { execFile } from "node:child_process";
import { readdir, readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { promisify } from "node:util";
import { context } from "esbuild";
import { designModules } from "./design-modules.mjs";

const run = promisify(execFile);

const designCSS = {
  name: "design-css",
  setup(build) {
    build.onResolve({ filter: /^design-tokens$/ }, () => ({
      path: "design-tokens",
      namespace: "design-css",
    }));

    build.onLoad({ filter: /.*/, namespace: "design-css" }, async () => {
      const watchFiles = ["go.mod", "go.sum"].map((file) => resolve(file));
      const watchDirs = [resolve(".")];

      async function trackGoSources(directory, recursive) {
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
        const contents = await readFile("dist/tokens.css");
        return { contents, loader: "css", watchFiles, watchDirs };
      } catch (error) {
        return {
          errors: [{ text: error.stderr?.trim() || error.message }],
          watchFiles,
          watchDirs,
        };
      }
    });
  },
};

const server = await context({
  entryPoints: { app: "browser/main.tsx", tokens: "design-tokens" },
  outdir: "browser",
  bundle: true,
  write: false,
  plugins: [designCSS, designModules],
  footer: { js: await readFile(new URL("./dev-reload.js", import.meta.url), "utf8") },
});

try {
  await server.watch();
  const { port } = await server.serve({ host: "127.0.0.1", port: 8080, servedir: "browser" });
  console.log(`http://127.0.0.1:${port}`);
} catch (error) {
  await server.dispose();
  throw error;
}
