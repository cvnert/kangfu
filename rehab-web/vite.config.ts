import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  plugins: [vue()],
  base: process.env.WEB_BASE || "/app/",
  server: {
    port: 5173,
    proxy: {
      "/v1": "http://127.0.0.1:8100",
      "/health": "http://127.0.0.1:8100",
    },
  },
  build: { target: "es2022", sourcemap: false },
});
