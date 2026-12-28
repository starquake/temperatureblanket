import { defineConfig } from "vite";
import preact from "@preact/preset-vite";

const server = "http://localhost:8080";

// The build lands inside the Go module, which embeds it (internal/web).
export default defineConfig({
  plugins: [preact()],
  build: { outDir: "../internal/web/dist", emptyOutDir: true },
  server: { proxy: { "/api": server, "/login": server, "/logout": server } },
});
