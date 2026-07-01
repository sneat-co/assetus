// Post-deploy smoke test for the assetus.app landing site. Fetches the live
// (or built) site and asserts the key pages render with their expected content,
// so a broken deploy (blank page, 404, missing section) fails before users see
// it. Static Astro output, so a plain fetch is enough — no browser needed.
//
// Usage: node scripts/post-deploy-smoke.mjs [baseUrl]
//   baseUrl defaults to https://assetus.app

const base = (process.argv[2] || 'https://assetus.app').replace(/\/$/, '');

const failures = [];
const check = (cond, msg) => {
  if (!cond) failures.push(msg);
};

async function get(path) {
  const url = base + path;
  const res = await fetch(url, { redirect: 'follow' });
  const body = await res.text();
  return { url, status: res.status, body };
}

console.log(`Smoke: ${base}`);

// Home page: 200 + brand + hero + the section anchors the nav links to.
const home = await get('/');
check(home.status === 200, `GET / → ${home.status}, want 200`);
check(/Assetus/.test(home.body), '/ missing "Assetus" brand');
check(
  /Know everything about/.test(home.body),
  '/ missing the hero headline',
);
for (const anchor of ['id="how-it-works"', 'id="track"', 'id="who"', 'id="why"']) {
  check(home.body.includes(anchor), `/ missing section ${anchor}`);
}

// Privacy page renders.
const privacy = await get('/privacy/');
check(privacy.status === 200, `GET /privacy/ → ${privacy.status}, want 200`);
check(/Privacy/.test(privacy.body), '/privacy/ missing "Privacy"');

// SEO/infra files exist.
for (const path of ['/sitemap-index.xml', '/robots.txt', '/favicon.svg']) {
  const r = await get(path);
  check(r.status === 200, `GET ${path} → ${r.status}, want 200`);
}

if (failures.length) {
  console.error(`\n❌ SMOKE FAILED (${failures.length}):`);
  failures.forEach((f) => console.error('   - ' + f));
  process.exit(1);
}
console.log('✅ SMOKE PASSED: landing pages render as expected.');
