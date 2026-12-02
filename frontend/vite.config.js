import { defineConfig } from 'vite'
const api = { '/api': { target: 'http://127.0.0.1:8080', ws: true } }
export default defineConfig({ server: { proxy: api }, preview: { proxy: api } })
