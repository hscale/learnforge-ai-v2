import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

const nm = (pkg: string) => path.resolve(__dirname, 'node_modules', pkg)

export default defineConfig({
  plugins: [react()],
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
