// Vortex Syncer UI. Chrome only (File System Access API). All text is inserted with textContent.
'use strict';

const $ = (id) => document.getElementById(id);
const IMG_EXT = /\.(jpe?g|png|webp|gif)$/i;

function h(tag, props, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (v !== false && v != null) el[k] = v;
  }
  for (const kid of kids.flat()) if (kid != null && kid !== false) el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
  return el;
}

async function api(method, path, body) {
  const opts = { method, headers: { 'X-Requested-With': 'vortex' }, credentials: 'same-origin' };
  if (body !== undefined) { opts.headers['Content-Type'] = 'application/json'; opts.body = JSON.stringify(body); }
  const res = await fetch(path, opts);
  if (res.status === 401 && !path.startsWith('/api/auth/')) { showLogin(); throw new Error('Session expired'); }
  if (res.status === 204) return null;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

// ---------- login / tabs ----------
function showLogin() { $('session').classList.add('hidden'); $('app').classList.add('hidden'); $('login').classList.remove('hidden'); }

async function start() {
  try {
    const me = await api('GET', '/api/auth/me');
    $('who').textContent = me.username;
    $('session').classList.remove('hidden');
    $('login').classList.add('hidden');
    $('app').classList.remove('hidden');
    show('sync');
  } catch { showLogin(); }
}

$('loginForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  $('loginErr').textContent = '';
  try {
    await api('POST', '/api/auth/login', { username: $('user').value, password: $('pass').value });
    $('pass').value = '';
    start();
  } catch (err) { $('loginErr').textContent = err.message; }
});
$('logout').addEventListener('click', async () => { await api('POST', '/api/auth/logout'); showLogin(); });

const TABS = { sync: ['Sync', renderSync], tree: ['Catalog', renderTree], licenses: ['Licenses', renderLicenses], settings: ['Settings', renderSettings] };
function show(name) {
  $('tabs').replaceChildren(...Object.entries(TABS).map(([k, [label]]) => h('button', { class: k === name ? 'on' : '', onclick: () => show(k) }, label)));
  for (const k of Object.keys(TABS)) $('tab-' + k).classList.toggle('hidden', k !== name);
  TABS[name][1]($('tab-' + name));
}

// ---------- local folder scan (File System Access API) ----------
const state = { files: new Map(), manifest: null, plan: null, source: null };

async function sha256(file) {
  const buf = await file.arrayBuffer();   // whole file in memory: fine for typical STLs; see docs for the limit
  const d = await crypto.subtle.digest('SHA-256', buf);
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, '0')).join('');
}

async function pool(items, limit, fn) {
  let i = 0;
  await Promise.all(Array.from({ length: Math.min(limit, items.length) }, async () => {
    while (i < items.length) { const item = items[i++]; await fn(item); }
  }));
}

async function entries(dir) {
  const out = [];
  for await (const e of dir.values()) out.push(e);
  return out.sort((a, b) => a.name.localeCompare(b.name));
}

async function scanFolder(root, onStatus) {
  state.files = new Map();
  const jobs = [];
  const manifest = { categories: [] };
  for (const cat of await entries(root)) {
    if (cat.kind !== 'directory') continue;
    const mc = { slug: cat.name, models: [] };
    for (const mod of await entries(cat)) {
      if (mod.kind !== 'directory') continue;
      const m = { folder: mod.name, info: null, infoHash: '', images: [], stl: null };
      for (const f of await entries(mod)) {
        if (f.kind !== 'file') continue;
        const file = await f.getFile();
        if (f.name.toLowerCase() === 'info.json') {
          const text = await file.text();
          try { m.info = JSON.parse(text); } catch { m.info = null; }
          m.infoHash = await sha256(new Blob([text]));
        } else if (IMG_EXT.test(f.name)) {
          const ref = { name: f.name, sha256: '', size: file.size };
          m.images.push(ref); jobs.push([ref, file]);
        } else if (/\.stl$/i.test(f.name) && !m.stl) {
          m.stl = { name: f.name, sha256: '', size: file.size }; jobs.push([m.stl, file]);
        }
      }
      mc.models.push(m);
    }
    manifest.categories.push(mc);
  }
  let done = 0;
  await pool(jobs, 3, async ([ref, file]) => {
    ref.sha256 = await sha256(file);
    state.files.set(ref.sha256, file);
    onStatus(`Hashing files… ${++done}/${jobs.length}`);
  });
  return manifest;
}


// ---------- ZIP (made by the harvester, or any zip with category/model/ files) ----------
async function readZip(file, onStatus) {
  const buf = new Uint8Array(await file.arrayBuffer()), dv = new DataView(buf.buffer);
  let e = buf.length - 22;
  while (e >= 0 && dv.getUint32(e, true) !== 0x06054b50) e--;
  if (e < 0) throw new Error('Not a valid zip file');
  const n = dv.getUint16(e + 10, true); let p = dv.getUint32(e + 16, true);
  const dec = new TextDecoder(), out = [];
  for (let i = 0; i < n; i++) {
    const method = dv.getUint16(p + 10, true), csize = dv.getUint32(p + 20, true), nl = dv.getUint16(p + 28, true), xl = dv.getUint16(p + 30, true), cl = dv.getUint16(p + 32, true), lo = dv.getUint32(p + 42, true);
    const path = dec.decode(buf.subarray(p + 46, p + 46 + nl));
    p += 46 + nl + xl + cl;
    if (path.endsWith('/')) continue;
    const start = lo + 30 + dv.getUint16(lo + 26, true) + dv.getUint16(lo + 28, true);
    let data = buf.subarray(start, start + csize);
    if (method === 8) data = new Uint8Array(await new Response(new Blob([data]).stream().pipeThrough(new DecompressionStream('deflate-raw'))).arrayBuffer());
    else if (method !== 0) throw new Error('Unsupported zip compression in ' + path);
    out.push({ path: path.replace(/^\.?\//, ''), data });
    if (i % 50 === 0) onStatus(`Reading zip… ${i}/${n}`);
  }
  // find the category/model/ level: the common prefix before it (a single wrapper folder) is dropped
  let parts = out.map((f) => f.path.split('/'));
  while (parts.length && parts.every((q) => q.length > 3) && new Set(parts.map((q) => q[0])).size === 1) parts = parts.map((q) => q.slice(1));
  state.files = new Map();
  const cats = new Map(), jobs = [];
  out.forEach((f, i) => {
    const q = parts[i]; if (q.length !== 3) return;
    const [cat, mod, name] = q;
    if (!cats.has(cat)) cats.set(cat, new Map());
    const mm = cats.get(cat);
    if (!mm.has(mod)) mm.set(mod, { folder: mod, info: null, infoHash: '', images: [], stl: null });
    const m = mm.get(mod), blob = new Blob([f.data]);
    if (name.toLowerCase() === 'info.json') jobs.push(async () => {
      const text = await blob.text();
      try { m.info = JSON.parse(text); } catch { m.info = null; }
      m.infoHash = await sha256(new Blob([text]));
    });
    else if (IMG_EXT.test(name)) { const ref = { name, sha256: '', size: blob.size }; m.images.push(ref); jobs.push(async () => { ref.sha256 = await sha256(blob); state.files.set(ref.sha256, blob); }); }
    else if (/\.stl$/i.test(name) && !m.stl) { m.stl = { name, sha256: '', size: blob.size }; jobs.push(async () => { m.stl.sha256 = await sha256(blob); state.files.set(m.stl.sha256, blob); }); }
  });
  let done = 0;
  await pool(jobs, 3, async (j) => { await j(); if (++done % 20 === 0) onStatus(`Hashing files… ${done}/${jobs.length}`); });
  return { categories: [...cats].map(([slug, mm]) => ({ slug, models: [...mm.values()] })) };
}

// saved local folder handle lives in IndexedDB (a handle cannot be stored on the server)
const idb = () => new Promise((res, rej) => {
  const r = indexedDB.open('vortex-syncer', 1);
  r.onupgradeneeded = () => r.result.createObjectStore('kv');
  r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error);
});
async function idbGet(k) { const db = await idb(); return new Promise((res) => { const q = db.transaction('kv').objectStore('kv').get(k); q.onsuccess = () => res(q.result); q.onerror = () => res(undefined); }); }
async function idbSet(k, v) { const db = await idb(); return new Promise((res, rej) => { const t = db.transaction('kv', 'readwrite'); t.objectStore('kv').put(v, k); t.oncomplete = res; t.onerror = () => rej(t.error); }); }

// ---------- Sync tab ----------
function renderSync(root) {
  const status = h('div', { class: 'dim' });
  const planBox = h('div');
  const setStatus = (t) => { status.textContent = t; };

  async function loadPlan(manifest, plan) {
    state.manifest = manifest; state.plan = plan;
    renderPlan(planBox, setStatus);
  }

  async function fromFolder(handle) {
    try {
      setStatus('Scanning folder…');
      const manifest = await scanFolder(handle, setStatus);
      setStatus('Comparing with the server…');
      await loadPlan(manifest, await api('POST', '/api/sync/plan', manifest));
      setStatus('Review the plan below, then apply.');
    } catch (err) { setStatus('Error: ' + err.message); }
  }

  const pick = h('button', { class: 'primary', onclick: async () => {
    if (!window.showDirectoryPicker) { setStatus('This browser has no File System Access API. Use Chrome.'); return; }
    let handle;
    try { handle = await window.showDirectoryPicker({ mode: 'read' }); } catch { return; }
    await fromFolder(handle);
  } }, 'Select folder');

  const zipIn = h('input', { type: 'file', accept: '.zip', class: 'hidden', onchange: async () => {
    const f = zipIn.files[0]; zipIn.value = '';
    if (!f) return;
    try {
      setStatus('Reading zip…');
      const manifest = await readZip(f, setStatus);
      if (!manifest.categories.length) { setStatus('The zip has no category/model/ folders.'); return; }
      setStatus('Comparing with the server…');
      await loadPlan(manifest, await api('POST', '/api/sync/plan', manifest));
      setStatus('Review the plan below, then apply.');
    } catch (err) { setStatus('Error: ' + err.message); }
  } });
  const zipBtn = h('button', { onclick: () => zipIn.click() }, 'Load zip');

  const readBtn = h('button', { onclick: async () => {
    try {
      const { read_source: src } = await api('GET', '/api/admin/settings');
      if (!src) { setStatus('No data source saved yet. Set one in Settings.'); return; }
      if (src.type === 'url') {
        setStatus('Reading data from the URL (downloading files)…');
        const r = await api('POST', '/api/admin/sources/read', {});
        await loadPlan(r.manifest, r.plan);
        setStatus('Review the plan below, then apply.');
      } else {
        const handle = await idbGet('read_folder');
        if (!handle) { setStatus('The saved folder is not available in this browser. Choose it again in Settings.'); return; }
        if ((await handle.requestPermission({ mode: 'read' })) !== 'granted') { setStatus('Folder permission denied.'); return; }
        await fromFolder(handle);
      }
    } catch (err) { setStatus('Error: ' + err.message); }
  } }, 'Read data (saved source)');

  root.replaceChildren(
    h('div', { class: 'card' },
      h('div', { class: 'row' }, pick, zipBtn, zipIn, readBtn),
      h('p', { class: 'dim' }, 'Select the root folder (category/model/ with info.json, images and an STL), load a zip with that structure (made in Settings → Data source), or read the saved data source. Nothing changes on the server until you apply the plan.'),
      status),
    planBox);
  if (state.plan) renderPlan(planBox, setStatus);
}

const ACTION_BADGE = { create: 'ok', update: 'warn', skip: '', error: 'bad' };

function renderPlan(box, setStatus) {
  const { plan } = state;
  const s = plan.summary;
  const deleteBoxes = plan.deletes.map((d) => ({ d, cb: h('input', { type: 'checkbox' }) }));
  const bar = h('i'), barWrap = h('div', { class: 'bar hidden' }, bar);
  const applicable = plan.models.some((m) => m.action === 'create' || m.action === 'update') || plan.deletes.length;

  const apply = h('button', { class: 'primary', disabled: !applicable, onclick: async () => {
    apply.disabled = true; barWrap.classList.remove('hidden');
    try {
      const blobs = plan.blobs;
      let done = 0;
      await pool(blobs, 4, async (sha) => {
        const file = state.files.get(sha);
        if (!file) throw new Error('A file to upload is no longer available; scan again.');
        const res = await fetch('/api/sync/blobs/' + sha, { method: 'PUT', headers: { 'X-Requested-With': 'vortex' }, body: file, credentials: 'same-origin' });
        if (!res.ok) throw new Error(`Upload of ${file.name} failed: ` + ((await res.json().catch(() => ({}))).error || res.status));
        bar.style.width = `${Math.round((++done / blobs.length) * 90)}%`;
        setStatus(`Uploading… ${done}/${blobs.length}`);
      });
      setStatus('Applying (processing images)…');
      const result = await api('POST', '/api/sync/apply', { ...state.manifest, delete: deleteBoxes.filter((x) => x.cb.checked).map((x) => x.d) });
      bar.style.width = '100%';
      const failed = result.models.filter((m) => m.error);
      setStatus(`Done. ${result.models.filter((m) => !m.error && m.action !== 'skip').length} applied, ${result.deleted} deleted, ${failed.length} failed.`);
      box.replaceChildren(h('div', { class: 'card' }, failed.map((m) => h('div', { class: 'err' }, `${m.category}/${m.folder}: ${m.error}`))));
      state.plan = null;
    } catch (err) { setStatus('Error: ' + err.message); apply.disabled = false; }
  } }, 'Apply plan');

  const rows = plan.models.map((m) => h('tr', {},
    h('td', {}, h('span', { class: 'badge ' + ACTION_BADGE[m.action] }, m.action)),
    h('td', {}, `${m.category}/${m.folder}`, h('div', { class: 'dim' }, `${m.vortexCode || '(code will be assigned)'} · ${m.title}`)),
    h('td', {}, m.license || '—', ' ', m.license ? h('span', { class: 'badge ' + (m.commercial ? 'ok' : 'warn') }, m.commercial ? 'commercial' : 'non-commercial') : null),
    h('td', {}, m.errors.map((e) => h('div', { class: 'err' }, e)), m.warnings.map((w) => h('div', { class: 'dim' }, '⚠ ' + w)))));

  box.replaceChildren(
    h('div', { class: 'card' },
      h('div', { class: 'row' },
        h('span', { class: 'badge ok' }, `${s.Create} new`), h('span', { class: 'badge warn' }, `${s.Update} updated`),
        h('span', { class: 'badge' }, `${s.Skip} unchanged`), h('span', { class: 'badge bad' }, `${s.Error} with errors`),
        h('span', { class: 'badge bad' }, `${s.Delete} to delete`), h('span', { class: 'badge' }, `${plan.blobs.length} files to upload`)),
      h('table', {}, h('thead', {}, h('tr', {}, ['Action', 'Model', 'License', 'Notes'].map((t) => h('th', {}, t)))), h('tbody', {}, rows))),
    plan.deletes.length ? h('div', { class: 'card' },
      h('h3', {}, 'No longer in the source (deleting needs your confirmation)'),
      deleteBoxes.map(({ d, cb }) => h('label', { style: 'display:block' }, cb, ' ', d.folder ? `${d.category}/${d.folder}` : `Whole category ${d.category} and all its models`))) : null,
    h('div', { class: 'row' }, apply), barWrap);
}

// ---------- Catalog (tree) tab ----------
async function renderTree(root) {
  root.replaceChildren(h('p', { class: 'dim' }, 'Loading…'));
  let data;
  try { data = await api('GET', '/api/admin/tree'); } catch (err) { root.replaceChildren(h('p', { class: 'err' }, err.message)); return; }
  const toggle = (path, id, cur) => async (e) => { e.target.disabled = true; await api('PATCH', `/api/admin/${path}/${id}`, { enabled: !cur }); renderTree(root); };
  let st = {};
  try { st = await api('GET', '/api/admin/settings'); } catch { /* keep default */ }
  const sd = st.sides || { mode: 'any' };
  const sideMsg = h('span', { class: 'dim' });
  const sideSel = h('select', { id: 'sidesSel' }, h('option', { value: 'any', selected: sd.mode !== 'category' }, 'Any (random from the whole catalog)'),
    data.categories.filter((c) => c.models.some((m) => m.visible)).map((c) => h('option', { value: String(c.code), selected: sd.mode === 'category' && sd.category === c.code }, `${String(c.code).padStart(3, '0')} · ${c.title}`)));
  sideSel.onchange = async () => {
    try {
      await api('PUT', '/api/admin/settings', { sides: sideSel.value === 'any' ? { mode: 'any' } : { mode: 'category', category: Number(sideSel.value) } });
      sideMsg.textContent = 'Saved. The store picks it up within about 30 seconds.';
    } catch (err) { sideMsg.textContent = 'Error: ' + err.message; }
  };
  const sidesCard = h('div', { class: 'card' }, h('h3', {}, 'Sides in the store'),
    h('p', { class: 'dim' }, 'The two side panels on wide screens show random models. Choose "Any" for the whole catalog, or one category.'),
    h('div', { class: 'row' }, sideSel, sideMsg));
  root.replaceChildren(sidesCard, ...(data.categories.length ? data.categories.map((c) => h('div', { class: 'card cat' },
    h('h3', { class: c.enabled ? '' : 'off' }, `${String(c.code).padStart(3, '0')} · ${c.title}`, h('span', { class: 'dim' }, c.slug),
      h('button', { onclick: toggle('categories', c.id, c.enabled) }, c.enabled ? 'Disable category' : 'Enable category')),
    c.models.map((m) => h('div', { class: 'model' + (m.enabled ? '' : ' off') },
      h('div', { class: 'thumbs' }, m.thumbs.slice(0, 3).map((u) => h('img', { src: u, alt: '', loading: 'lazy' }))),
      h('div', {}, h('strong', {}, m.title), ' ', h('span', { class: 'dim' }, m.vortexCode), h('br'),
        h('span', { class: 'badge ' + (m.commercial ? 'ok' : 'warn') }, m.commercial ? 'commercial' : 'non-commercial'), ' ',
        m.license ? h('span', { class: 'badge' }, m.license) : null, ' ',
        h('span', { class: 'badge ' + (m.visible ? 'ok' : '') }, m.visible ? 'visible' : 'hidden'),
        m.warnings.map((w) => h('span', { class: 'badge bad', style: 'margin-left:4px' }, w))),
      h('button', { onclick: toggle('models', m.id, m.enabled) }, m.enabled ? 'Disable' : 'Enable'))))) : [h('p', { class: 'dim' }, 'No models yet. Use the Sync tab.')]));
}

// ---------- Licenses tab ----------
async function renderLicenses(root) {
  let data;
  try { data = await api('GET', '/api/admin/licenses'); } catch (err) { root.replaceChildren(h('p', { class: 'err' }, err.message)); return; }
  const code = h('input', { type: 'text', placeholder: 'Code (as in info.json)' });
  const desc = h('input', { type: 'text', placeholder: 'Description' });
  const com = h('select', {}, h('option', { value: 'true' }, 'Commercial'), h('option', { value: 'false' }, 'Non-commercial'));
  const msg = h('div', { class: 'err' });
  const unknown = [...new Set((state.plan?.models || []).filter((m) => m.license && m.warnings.some((w) => w.startsWith('unknown license'))).map((m) => m.license))];
  root.replaceChildren(
    h('div', { class: 'card' }, h('h3', {}, 'Add a license'),
      unknown.length ? h('p', { class: 'dim' }, 'Unknown in the last plan: ', unknown.map((u) => h('button', { onclick: () => { code.value = u; } }, u))) : null,
      h('div', { class: 'row' }, code, desc, com, h('button', { class: 'primary', onclick: async () => {
        try { await api('POST', '/api/admin/licenses', { code: code.value, description: desc.value, commercial: com.value === 'true' }); renderLicenses(root); } catch (e) { msg.textContent = e.message; }
      } }, 'Add')), msg),
    h('div', { class: 'card' }, h('table', {}, h('thead', {}, h('tr', {}, ['Code', 'Description', 'Commercial'].map((t) => h('th', {}, t)))),
      h('tbody', {}, data.licenses.map((l) => h('tr', {}, h('td', {}, l.code), h('td', {}, l.description),
        h('td', {}, h('select', { onchange: async (e) => { await api('PUT', '/api/admin/licenses/' + encodeURIComponent(l.code), { description: l.description, commercial: e.target.value === 'true' }); } },
          h('option', { value: 'true', selected: l.commercial }, 'Commercial'), h('option', { value: 'false', selected: !l.commercial }, 'Non-commercial'))))))),
      data.licenses.length ? null : h('p', { class: 'dim' }, 'No licenses yet.')));
}

// ---------- Settings tab ----------
async function renderSettings(root) {
  let s;
  try { s = await api('GET', '/api/admin/settings'); } catch (err) { root.replaceChildren(h('p', { class: 'err' }, err.message)); return; }
  const msg = h('div', { class: 'dim' });
  const nc = h('input', { type: 'checkbox', checked: s.show_non_commercial !== false, onchange: async () => {
    await api('PUT', '/api/admin/settings', { show_non_commercial: nc.checked }); msg.textContent = 'Saved.';
  } });

  const src = s.read_source || { type: 'url', value: '' };
  const type = h('select', {}, h('option', { value: 'url', selected: src.type === 'url' }, 'URL'), h('option', { value: 'folder', selected: src.type === 'folder' }, 'Local folder'));
  const url = h('input', { type: 'url', placeholder: 'https://…', value: src.type === 'url' ? src.value : '' });
  const folderName = h('span', { class: 'dim' }, src.type === 'folder' ? src.value : '');
  let pendingHandle = null;
  const chooseFolder = h('button', { onclick: async () => {
    if (!window.showDirectoryPicker) { msg.textContent = 'Use Chrome for local folders.'; return; }
    try { pendingHandle = await window.showDirectoryPicker({ mode: 'read' }); folderName.textContent = pendingHandle.name; } catch { /* cancelled */ }
  } }, 'Choose folder');
  const sync = () => { url.classList.toggle('hidden', type.value !== 'url'); chooseFolder.classList.toggle('hidden', type.value !== 'folder'); folderName.classList.toggle('hidden', type.value !== 'folder'); };
  type.addEventListener('change', sync); sync();

  const harvesterLink = h('a', { style: 'padding:8px 14px;border-radius:10px;text-decoration:none;cursor:grab;background:var(--grad);color:#fff;font-weight:700', title: 'Drag me to the bookmarks bar' }, '⚡ Vortex harvester');
  const copyBtn = h('button', {}, 'Copy bookmarklet');
  fetch('harvest.js').then((r) => r.text()).then((code) => {
    const href = 'javascript:' + encodeURIComponent(code);
    harvesterLink.setAttribute('href', href);
    copyBtn.onclick = async () => { await navigator.clipboard.writeText(href); msg.textContent = 'Copied. Create a bookmark and paste it as its URL.'; };
  });

  const save = h('button', { class: 'primary', onclick: async () => {
    try {
      let value;
      if (type.value === 'url') value = url.value.trim();
      else { if (pendingHandle) await idbSet('read_folder', pendingHandle); value = folderName.textContent; }
      await api('PUT', '/api/admin/settings', { read_source: value ? { type: type.value, value } : null });
      msg.textContent = 'Data source saved.';
      if (type.value === 'url' && value) { window.open(value, '_blank'); msg.textContent = 'Data source saved. The site opened in a new tab: log in there, then run the harvester (below).'; }
    } catch (err) { msg.textContent = 'Error: ' + err.message; }
  } }, 'Save source');

  root.replaceChildren(
    h('div', { class: 'card' }, h('label', {}, nc, ' Show non-commercial models in the public catalog')),
    h('div', { class: 'card' }, h('h3', {}, 'Data source for "Read data"'),
      h('p', { class: 'dim' }, 'The site to read (a URL, read by the harvester after you log in) or a local folder this browser can read.'),
      h('div', { class: 'row' }, type, url, chooseFolder, folderName, save)),
    h('div', { class: 'card' }, h('h3', {}, 'Harvester (reads the site after you log in)'),
      h('p', { class: 'dim' }, 'A page cannot read another site, so the reading runs inside the site you are logged in to. 1) Save the source: the site opens in a new tab and you log in. 2) Drag this button to your bookmarks bar (or use Copy) and click it on the page that lists the categories. 3) Pick categories, press Read, and it downloads a zip. 4) Back in Sync, use Load zip.'),
      h('div', { class: 'row' }, harvesterLink, copyBtn)),
    msg);
}

start();
