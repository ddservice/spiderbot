import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { App } from './App';
import { LIFFProvider } from './lib/liff';
import { APP_BASE, restoreLiffState } from './lib/liffState';
import './index.css';

// LIFF delivers deep links as ?liff.state=/member/campaigns. Rewrite the URL
// BEFORE the router mounts, otherwise every deep link lands on the index route.
restoreLiffState();

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: true,
      staleTime: 15_000,
    },
  },
});

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter basename={APP_BASE}>
        <LIFFProvider>
          <App />
        </LIFFProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>
);

// PWA: the same service worker the legacy panel uses (static-asset caching +
// push notifications). Registered here so the SPA gets install + offline parity.
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/static/js/service-worker.js').catch(() => {});
  });
}
