import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { ApolloProvider } from '@apollo/client/react'
import { BrowserRouter } from 'react-router'

// Self-hosted fonts: bundled into the build, no requests to Google.
import '@fontsource/saira-stencil-one/400.css'
import '@fontsource/rajdhani/600.css'
import '@fontsource/rajdhani/700.css'
import '@fontsource-variable/inter/index.css'
import '@fontsource-variable/jetbrains-mono/index.css'

import './styles/global.css'
import { createApolloClient } from './api/client'
import App from './App.tsx'

// The browser decides the URLs: same host as the page, ws:// or wss://
// to match http:// or https://.
const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
const client = createApolloClient({
  httpUrl: '/graphql',
  wsUrl: `${wsProtocol}//${window.location.host}/graphql`,
})

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ApolloProvider client={client}>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </ApolloProvider>
  </StrictMode>,
)
