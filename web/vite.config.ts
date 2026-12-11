import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

// The SPA is served by the Go binary at /app/* (go:embed), so assets must be
// addressed under that base. In dev, Vite proxies the API to the Go server.
export default defineConfig({
  base: '/app/',
  plugins: [react(), tailwindcss()],
  build: {
    // Embedded by internal/webui (go:embed all:dist) so production stays one
    // Go binary with no Node runtime.
    outDir: '../internal/webui/dist',
    emptyOutDir: true,
    sourcemap: false,
  },
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false },
      '/mobilocate': { target: 'http://127.0.0.1:8080', changeOrigin: false },
      '/data': { target: 'http://127.0.0.1:8080', changeOrigin: false },
    },
  },
});
