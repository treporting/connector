//	vitest for the viewer, as in viewer-trace
//
//	The sources are .js files holding JSX, which webpack hands to babel-loader
//	with preset-react; vite reads JSX only in .jsx. So this plugin asks vite's
//	own transformer for it - why this and not @vitejs/plugin-react is said in
//	viewer-trace/vitest.config.mjs.

import { transformWithOxc } from "vite";
import { defineConfig } from "vitest/config";

const jsxInJs = {
	name: "jsx-in-js",
	enforce: "pre",
	async transform(code, id) {
		if (!/\/src\/.*\.js$/.test(id)) {
			return null;
		}
		return transformWithOxc(code, id, { lang: "jsx" });
	},
};

export default defineConfig({
	plugins: [jsxInJs],
	//	the build counter webpack writes in; a test renders without it
	define: {
		VIEWER_BUILD: JSON.stringify("test"),
	},
	test: {
		environment: "jsdom",
		include: ["src/**/*.test.js"],
	},
});
