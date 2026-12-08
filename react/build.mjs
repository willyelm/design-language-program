import { build } from "esbuild";
import { copyFile } from "node:fs/promises";
import { designModules } from "./design-modules.mjs";

await Promise.all([
  build({ entryPoints: ["react/main.tsx"], bundle: true, minify: true, outfile: "dist/app.js", plugins: [designModules] }),
  copyFile("react/index.html", "dist/index.html"),
]);
