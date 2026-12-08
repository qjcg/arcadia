import { defineConfig } from "vite";
import { viteSingleFile } from "vite-plugin-singlefile";

const singleFile = process.env.SINGLE_FILE === "1";

export default defineConfig({
  base: "./",
  plugins: singleFile
    ? [viteSingleFile({ outputFileName: "under-the-bridge.html" })]
    : [],
  server: { host: "127.0.0.1" },
  preview: { host: "127.0.0.1", port: 4173 },
  build: {
    outDir: singleFile ? "dist-single" : "dist",
    emptyOutDir: true,
  },
});
