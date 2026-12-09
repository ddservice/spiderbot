const CACHE_NAME = 'spider-bot-v5-offline';
const STATIC_ASSETS = [
  '/static/css/',
  '/static/js/',
  '/static/img/',
  '/admin/dashboard',
  '/admin/campaigns',
  '/admin/templates',
  '/admin/photos',
  '/admin/mobilocate',
  '/admin/analytics',
  '/admin/settings',
  '/admin/users',
  '/admin/webhooks',
];

// Install — cache core assets
self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => {
      return cache.addAll(STATIC_ASSETS);
    }).catch(() => {})
  );
  self.skipWaiting();
});

// Activate — clean old caches
self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((names) => {
      return Promise.all(
        names.filter((n) => n !== CACHE_NAME).map((n) => caches.delete(n))
      );
    }).catch(() => {})
  );
  self.clients.claim();
});

// Fetch — network first, fallback to cache
self.addEventListener('fetch', (event) => {
  event.respondWith(
    fetch(event.request)
      .then((resp) => {
        // Clone response to cache it
        const clone = resp.clone();
        caches.open(CACHE_NAME).then((cache) => cache.put(event.request, clone));
        return resp;
      })
      .catch(() => {
        return caches.match(event.request);
      })
  );
});

// Background sync for offline events
self.addEventListener('sync', (event) => {
  if (event.tag === 'sync-data') {
    event.waitUntil(syncData());
  }
});

async function syncData() {
  // Sync pending data when connection restores
  const cache = await caches.open(CACHE_NAME);
  const keys = await cache.keys();
  // Process pending requests
  return Promise.all(keys.map((req) => fetch(req)));
}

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
  event.waitUntil(
    self.clients.openWindow('/admin/dashboard')
  );
});
