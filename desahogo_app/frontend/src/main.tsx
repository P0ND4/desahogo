import React from 'react'
import {createRoot} from 'react-dom/client'
import './styles/index.css'
import App from './App'

// In a plain browser (demo mode) there is no translucent native window behind the page.
if (!('go' in window)) document.documentElement.style.background = '#131314'

createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App/>
  </React.StrictMode>,
)
