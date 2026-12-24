import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

// Self-hosted fonts: bundled into the build, no requests to Google.
import '@fontsource/saira-stencil-one/400.css'
import '@fontsource/rajdhani/600.css'
import '@fontsource/rajdhani/700.css'
import '@fontsource-variable/inter/index.css'
import '@fontsource-variable/jetbrains-mono/index.css'

import './styles/global.css'
import App from './App.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)