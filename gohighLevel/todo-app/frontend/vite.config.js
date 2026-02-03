import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Vite configuration
// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 3000,
    host: '0.0.0.0', // Allow external connections (needed for Docker/K8s)
  },
  // Build output directory
  build: {
    outDir: 'dist',
  },
})
