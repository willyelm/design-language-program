import { build } from "esbuild";
import { copyFile } from "node:fs/promises";

await Promise.all([
  build({ entryPoints: ["browser/main.tsx"], bundle: true, minify: true, outfile: "dist/app.js" }),
  copyFile("browser/index.html", "dist/index.html"),
]);
