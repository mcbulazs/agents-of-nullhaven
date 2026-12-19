/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Release/dev builds land in internal/web/dist/app, which the Go server embeds.
// internal/web/dist/.gitkeep stays outside outDir, so emptyOutDir never touches tracked files.
const app = "http://app:8080"; // the compose service

export default defineConfig({
  plugins: [react()],
  build: {
    outDir: "../internal/web/dist/app",
    emptyOutDir: true,
  },
  server: {
    host: "0.0.0.0",
    port: 5173,
    proxy: {
      "/ws": { target: app, ws: true, changeOrigin: true },
      "/api": { target: app, changeOrigin: true },
      "/debug": { target: app, changeOrigin: true },
      "/healthz": { target: app, changeOrigin: true },
    },
  },
  test: {
    environment: "node",
  },
});
