import { build } from "esbuild";
import { copyFile } from "node:fs/promises";
import { designModules } from "./design-modules.mjs";

await Promise.all([
  build({ entryPoints: ["browser/main.tsx"], bundle: true, minify: true, outfile: "dist/app.js", plugins: [designModules] }),
  copyFile("browser/index.html", "dist/index.html"),
]);
