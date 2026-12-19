/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Release/dev builds land in internal/web/dist/app, which the Go server embeds.
// internal/web/dist/.gitkeep stays outside outDir, so emptyOutDir never touches tracked files.
const app = "http://app:8080"; // the compose service

type ProxyEvents = { on(event: "proxyReqWs", fn: (req: { setHeader(name: string, value: string): void }) => void): void };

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
      "/ws": {
        target: app,
        ws: true,
        changeOrigin: true, // rewrites Host, but not Origin: the server's same-origin check needs both
        configure: (proxy) => {
          // Vite's ProxyServer is an EventEmitter, but its type needs @types/node, which we don't install.
          (proxy as unknown as ProxyEvents).on("proxyReqWs", (proxyReq) => proxyReq.setHeader("origin", app));
        },
      },
      "/api": { target: app, changeOrigin: true },
      "/debug": { target: app, changeOrigin: true },
      "/healthz": { target: app, changeOrigin: true },
    },
  },
  test: {
    environment: "node",
  },
});
