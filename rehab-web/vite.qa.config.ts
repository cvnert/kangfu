import { defineConfig, mergeConfig } from "vite";
import base from "./vite.config.ts";
export default mergeConfig(
  base,
  defineConfig({
    server: {
      port: 5174,
      proxy: {
        "/v1": "http://127.0.0.1:18101",
        "/health": "http://127.0.0.1:18101",
      },
    },
  }),
);
