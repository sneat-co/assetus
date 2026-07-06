// Edge router for the single assetus.app origin.
//
//   reserved public path -> landing (static asset, or its own 404)
//   everything else       -> root-mounted Angular SPA (index.app.html shell)
//
// The landing owns `/` (index.html); the Angular app is mounted at the root and
// its SPA shell is stored as index.app.html so the two never collide. See
// backstage ADR 0001 and sneat-libs docs/extension-standards/routing-and-deployment.md.
//
// Canonical reserved-path contract: @sneat/core reserved-public-path.ts. Inlined
// here to keep this Worker dependency-free — KEEP IN SYNC with that source.

// Locale codes whose /{locale}/* subtree is landing content. Explicit list, NOT
// "any two-letter segment": /my (the personal dashboard) is also two letters and
// must stay an application route.
const RESERVED_LOCALES = ['en'];

// Firebase Auth serves its sign-in handler + helpers under /__/ (e.g.
// /__/auth/handler, /__/auth/iframe, /__/firebase/init.json). The app keeps
// authDomain = the current origin (assetus.app) for same-origin sign-in, but
// assetus.app is served by this Worker, not Firebase Hosting — so reverse-proxy
// /__/ to the project's Firebase Hosting origin, which serves the real handler.
const FIREBASE_HOSTING_HOST = 'sneat-eur3-1.firebaseapp.com';

function isReservedPublicPath(pathname) {
  let p = pathname || '/';
  if (p.length > 1 && p.endsWith('/')) p = p.replace(/\/+$/, '') || '/';
  if (p === '/') return true;
  if (RESERVED_LOCALES.includes(p.split('/')[1])) return true;
  if (p === '/static' || p.startsWith('/static/')) return true;
  if (p === '/.well-known' || p.startsWith('/.well-known/')) return true;
  if (p === '/robots.txt') return true;
  if (/^\/sitemap[-\w]*\.xml$/.test(p)) return true;
  if (p === '/favicon.ico' || p === '/favicon.svg') return true;
  if (p === '/manifest.webmanifest') return true;
  return false;
}

// Primary domain: yachtius.com is canonical. yachtius.app is a redirect-only
// alias.
const PRIMARY_HOST = 'yachtius.com';
const ALIAS_HOSTS = ['yachtius.app', 'www.yachtius.app'];

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    // Canonical-host redirect: send the .app alias (and its www) to the same
    // path+query on yachtius.com (301, permanent). Runs before everything —
    // including the /__/ auth proxy — so there is a single canonical origin for
    // SEO and Firebase auth. Preview hosts (localhost, *.workers.dev) are left
    // alone for development.
    if (ALIAS_HOSTS.includes(url.hostname)) {
      url.hostname = PRIMARY_HOST;
      return Response.redirect(url.toString(), 301);
    }

    const p = url.pathname;

    // Firebase Auth handler + helpers (/__/*) -> reverse-proxy to Firebase
    // Hosting, which serves them. Keeps sign-in same-origin on assetus.app.
    if (p === '/__' || p.startsWith('/__/')) {
      const upstream = new URL(url);
      upstream.protocol = 'https:';
      upstream.hostname = FIREBASE_HOSTING_HOST;
      upstream.port = '';
      const headers = new Headers(request.headers);
      headers.delete('host'); // let fetch set Host from the upstream URL
      return fetch(upstream.toString(), {
        method: request.method,
        headers,
        body:
          request.method === 'GET' || request.method === 'HEAD'
            ? undefined
            : request.body,
        redirect: 'manual',
      });
    }

    // Legacy /pwa/* backward compatibility -> root-mounted route (permanent).
    if (p === '/pwa' || p.startsWith('/pwa/')) {
      url.pathname = p.slice('/pwa'.length) || '/';
      return Response.redirect(url.toString(), 301);
    }

    // Legacy flat landing pages moved under /{locale}/* -> permanent redirect
    // (they predate this routing model; without this they'd fall to the app).
    if (p === '/privacy' || p === '/privacy/') {
      url.pathname = '/en/privacy';
      return Response.redirect(url.toString(), 301);
    }

    // Serve a matching static asset: landing pages + the app's JS/CSS/assets.
    const res = await env.ASSETS.fetch(request);
    if (res.status !== 404) return res;

    // Asset miss. Reserved public space never falls back to the app shell — a
    // missing landing page or static file 404s as itself.
    if (isReservedPublicPath(p)) return res;

    // Application deep link (e.g. /space/..., /my, /login) -> serve the Angular
    // SPA shell so the client router can take over. Fetch the shell and return
    // it as 200 under the REQUESTED url — following any html_handling redirect
    // (Cloudflare Assets rewrites `/index.app.html` -> `/index.app`) so the deep
    // link keeps its URL instead of bouncing the browser to the shell path.
    const shellUrl = new URL('/index.app.html', url.origin);
    let shell = await env.ASSETS.fetch(new Request(shellUrl, request));
    if (shell.status >= 301 && shell.status <= 308) {
      const loc = shell.headers.get('location');
      if (loc) {
        shell = await env.ASSETS.fetch(
          new Request(new URL(loc, url.origin), request),
        );
      }
    }
    return new Response(shell.body, { status: 200, headers: shell.headers });
  },
};
