import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// В режиме разработки запросы к API проксируются на шлюз (localhost:8080);
// в контейнере ту же роль выполняет nginx (см. web/nginx.conf).
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/graphql": "http://localhost:8080",
      "/media": "http://localhost:8080",
    },
  },
});
