import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The Go server (leviathan serve --dev) during development. In Docker
// (compose.dev.yaml) it's the api container instead of localhost.
const goServer = process.env.LEVIATHAN_API ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],

  build: {
    // Build straight into the folder the Go binary embeds (web/embed.go).
    outDir: '../web/dist',
    // outDir is outside this project, so Vite won't clear it unless told to.
    emptyOutDir: true,
  },

  server: {
    // Send API calls to Go so the browser sees one origin (cookies just work).
    // Host and Origin stay localhost:5173, which keeps Go's same-origin checks happy.
    proxy: {
      '/api': goServer,
      '/graphql': { target: goServer, ws: true },
    },
  },
})
