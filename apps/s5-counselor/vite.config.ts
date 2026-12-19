import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  base: "/counselor/",
  plugins: [vue()],
  server: {
    host: "0.0.0.0",
    port: 5178,
  },
  build: {
    outDir: "dist",
  },
});
