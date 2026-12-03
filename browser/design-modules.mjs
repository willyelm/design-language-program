import { execFile } from "node:child_process";
import { promisify } from "node:util";

const run = promisify(execFile);

// Runs CSS modules through the design language, so @modifier blocks
// compile before esbuild scopes the class names.
export const designModules = {
  name: "design-modules",
  setup(build) {
    build.onLoad({ filter: /\.module\.css$/ }, async ({ path }) => {
      try {
        const { stdout } = await run("go", ["run", ".", "css", path]);
        return { contents: stdout, loader: "local-css" };
      } catch (error) {
        return { errors: [{ text: error.stderr?.trim() || error.message }] };
      }
    });
  },
};
