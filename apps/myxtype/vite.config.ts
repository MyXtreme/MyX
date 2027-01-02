import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  // The API on the app's own origin, as the edge serves it in production, so
  // the session cookie needs no CORS.
  server: { proxy: { '/v1': 'http://localhost:8080' } },
  // Two pages: the app, and the privacy page, which needs none of its code.
  build: {
    rolldownOptions: { input: ['index.html', 'privacy/index.html'] },
  },
})
