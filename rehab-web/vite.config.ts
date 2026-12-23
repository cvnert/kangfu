import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  plugins: [vue()],
  base: process.env.WEB_BASE || "/app/",
  server: {
    port: 5173,
    proxy: {
      "/v1": process.env.REHAB_API_PROXY || "http://127.0.0.1:8100",
      "/health": process.env.REHAB_API_PROXY || "http://127.0.0.1:8100",
    },
  },
  build: { target: "es2022", sourcemap: false },
});
