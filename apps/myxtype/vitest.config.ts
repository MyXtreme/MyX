import { defineConfig } from 'vitest/config'

// Apart from vite.config.ts: Vitest 3 is typed against Vite 7, the app's
// plugins against Vite 8.
export default defineConfig({
  test: {
    // Node 25+ has its own localStorage, undefined without a file to keep it
    // in, and Vitest won't put jsdom's over it. Off, the tests get jsdom's.
    poolOptions: { forks: { execArgv: ['--no-experimental-webstorage'] } },
  },
})
