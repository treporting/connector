//	eslint for the viewer, the rules of viewer-trace
//
//	no-undef and no-unused-vars are what the Go side gets from the compiler;
//	no-use-before-define catches a variable read in its own initialiser. Why
//	each of them is there is said in viewer-trace/eslint.config.js. The two
//	react rules keep no-unused-vars from reporting every component that is
//	only used inside JSX.
import globals from "globals";
import react from "eslint-plugin-react";

export default [
	{
		files: ["src/**/*.js"],
		languageOptions: {
			ecmaVersion: 2022,
			sourceType: "module",
			parserOptions: { ecmaFeatures: { jsx: true } },
			//	VIEWER_BUILD is webpack's, replaced by a literal at build time
			globals: { ...globals.browser, VIEWER_BUILD: "readonly" },
		},
		plugins: { react },
		rules: {
			"no-undef": "error",
			"no-unused-vars": ["error", { args: "after-used", argsIgnorePattern: "^_" }],
			"no-use-before-define": ["error", { functions: false, classes: false, variables: true }],
			"react/jsx-uses-react": "error",
			"react/jsx-uses-vars": "error",
		},
	},
];
