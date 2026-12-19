import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  base: "/ops/",
  plugins: [vue()],
  server: {
    host: "0.0.0.0",
    port: 5179,
  },
  build: {
    outDir: "dist",
  },
});
