const path = require("path");
const HtmlWebPackPlugin = require("html-webpack-plugin");
const webpack = require("webpack");
module.exports = {
  // development, and only for `npm run dev`
  //
  //	`npm run build` passes --mode production, which the cli takes over
  //	this. Until 2026-09-12 it did not, so the container served the
  //	development build: unminified, every module wrapped in eval, and
  //	the whole of bootstrap and react in readable source. That is 15 MB
  //	over the wire for a page whose production build is under 2.
  mode: "development",
  entry: {
	settings: "./src/app-connector-settings.js",
	jfrog: "./src/app-connector-jfrog.js",
	github: "./src/app-connector-github.js",
	svn: "./src/app-connector-svn.js",
	bitbucket: "./src/app-connector-bitbucket.js",
	confluence: "./src/app-connector-confluence.js",
	jira: "./src/app-connector-jira.js",
  },
  //	the source map of each bundle, dist/<bundle>.js.map, for the object
  //	code report: tools finds the functions of a bundle in it by their
  //	place in the source. Hidden, so a bundle names no map and a browser
  //	asks for none; the image leaves the maps out, see the Dockerfile.
  devtool: "hidden-source-map",
  output: {
    path: path.resolve(__dirname, "dist"), // output folder
//    publicPath: "/",
  },
  module: {
    rules: [
      {
        test: /\.?js$/,
        exclude: /node_modules/,
        use: {
          loader: "babel-loader",
          options: {
            presets: ["@babel/preset-env", ["@babel/preset-react", { runtime: "automatic" }]],
          },
        },
      },
      {
        test: /\.css$/,
        use: [
          "style-loader",
          "css-loader", // for styles
        ],
      },
    ],
  },
  plugins: [
    //	the build's own number, which the band shows at its left end
    //
    //	VIEWER_BUILD comes in as an environment variable and is replaced by a
    //	literal here, as in viewer-trace. The Dockerfile takes it as a build
    //	arg; an empty one leaves "unknown" - a number nobody set is worse than
    //	none.
    new webpack.DefinePlugin({
      VIEWER_BUILD: JSON.stringify(process.env.VIEWER_BUILD || "unknown"),
    }),
    new HtmlWebPackPlugin({
			hash: true,
            title: 'connector settings',
			template: "./src/index.html",
			chunks: ['settings'],
			filename: "./app-connector-settings.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector svn',
			template: "./src/index.html",
			chunks: ['svn'],
			filename: "./app-connector-svn.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector jfrog',
			template: "./src/index.html",
			chunks: ['jfrog'],
			filename: "./app-connector-jfrog.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector github',
			template: "./src/index.html",
			chunks: ['github'],
			filename: "./app-connector-github.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector bitbucket',
			template: "./src/index.html",
			chunks: ['bitbucket'],
			filename: "./app-connector-bitbucket.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector confluence',
			template: "./src/index.html",
			chunks: ['confluence'],
			filename: "./app-connector-confluence.html"
		}),
		new HtmlWebPackPlugin({
			hash: true,
            title: 'connector jira',
			template: "./src/index.html",
			chunks: ['jira'],
			filename: "./app-connector-jira.html"
		})
  ],
};