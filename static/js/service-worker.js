const CACHE_NAME = 'spider-bot-v5-static';

// Only static assets are cacheable. Authenticated pages and API responses are
// NEVER cached: a cached redirect or login page under an /admin/* URL caused
// endless refresh loops for returning users (stale 303s served while the
// network hiccupped, or offline).
const PRECACHE = [
  '/manifest.json',
  '/static/img/icon-192.png',
  '/static/img/icon-512.png',
];

// Install — cache the manifest and icons only
self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll(PRECACHE)).catch(() => {})
  );
  self.skipWaiting();
});

// Activate — clean old caches
self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((names) =>
      Promise.all(names.filter((n) => n !== CACHE_NAME).map((n) => caches.delete(n)))
    ).catch(() => {})
  );
  self.clients.claim();
});

// Fetch — stale-while-revalidate for /static/* only; everything else goes
// straight to the network (pages, API, redirects must never be served stale).
self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url);
  if (url.origin !== self.location.origin) return;
  if (event.request.method !== 'GET') return;
  if (!url.pathname.startsWith('/static/')) return;

  event.respondWith(
    caches.match(event.request).then((cached) => {
      const network = fetch(event.request)
        .then((resp) => {
          // Cache only clean 2xx responses — never redirects or errors.
          if (resp.ok && resp.status >= 200 && resp.status < 300) {
            const clone = resp.clone();
            caches.open(CACHE_NAME).then((cache) => cache.put(event.request, clone));
          }
          return resp;
        })
        .catch(() => cached || Response.error());
      return cached || network;
    })
  );
});

// Push notifications
self.addEventListener('push', (event) => {
  const data = event.data ? event.data.json() : {};
  const title = data.title || 'SPIDER-BOT v5';
  const options = {
    body: data.body || 'มีข้อมูลใหม่',
    icon: '/static/img/icon-192.png',
    badge: '/static/img/icon-192.png',
    vibrate: [200, 100, 200],
  };
  event.waitUntil(self.registration.showNotification(title, options));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  event.waitUntil(self.clients.openWindow('/app/admin/dashboard'));
});