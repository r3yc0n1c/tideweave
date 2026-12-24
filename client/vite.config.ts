import { defineConfig, loadEnv } from "vite";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, "..", "");
  return {
    envDir: "..",
    plugins: [tailwindcss()],
    server: {
      port: Number(env.CLIENT_PORT) || 31337,
      strictPort: true,
    },
  };
});
