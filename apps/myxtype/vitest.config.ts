import { availableParallelism } from 'node:os'
import { defineConfig } from 'vitest/config'

// Apart from vite.config.ts: Vitest 3 is typed against Vite 7, the app's
// plugins against Vite 8.
export default defineConfig({
  test: {
    // One worker per file can starve a throttled laptop until Vitest's own
    // calls time out. Vitest's default is one less than the cores: kept where
    // that is lower, as on the CI runners.
    maxWorkers: Math.max(1, Math.min(5, availableParallelism() - 1)),
    // Node 25+ has its own localStorage, undefined without a file to keep it
    // in, and Vitest won't put jsdom's over it. Off, the tests get jsdom's.
    poolOptions: { forks: { execArgv: ['--no-experimental-webstorage'] } },
  },
})
