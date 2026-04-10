import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'
import fs from 'fs'

const nm = (pkg: string) => path.resolve(__dirname, 'node_modules', pkg)

// Generate build version file on each build
const buildVersionPlugin = () => ({
  name: 'build-version',
  closeBundle() {
    const version = Date.now().toString(36)
    fs.writeFileSync(
      path.resolve(__dirname, 'dist', 'build-version.json'),
      JSON.stringify({ version, builtAt: new Date().toISOString() })
    )
  },
})

// Production builds must not silently fall back to localhost. If VITE_API_URL
// isn't in the environment, fail fast so a misconfigured deploy can't ship
// a bundle that calls http://localhost:9090 from a production origin.
if (process.env.NODE_ENV !== 'development' && !process.env.VITE_API_URL) {
  const isBuild = process.argv.includes('build')
  if (isBuild) {
    throw new Error(
      'VITE_API_URL must be set for production builds. ' +
        'Example: VITE_API_URL=https://app-api.isobpms.com npx vite build',
    )
  }
}

export default defineConfig({
  plugins: [react(), buildVersionPlugin()],
  resolve: {
    alias: {
      // DuraDX source lives outside app/ — resolve all its peer deps from our node_modules
      'react': nm('react'),
      'react-dom': nm('react-dom'),
      'react/jsx-runtime': nm('react/jsx-runtime'),
      'react/jsx-dev-runtime': nm('react/jsx-dev-runtime'),
      'zustand': nm('zustand'),
      '@xyflow/react': nm('@xyflow/react'),
      '@xyflow/system': nm('@xyflow/system'),
    },
  },
  optimizeDeps: {
    include: ['@duradx/workflow-builder-react', '@xyflow/react', 'zustand'],
  },
})
