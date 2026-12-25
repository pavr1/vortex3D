// Vortex Syncer UI. All text is inserted with textContent.
'use strict';

const $ = (id) => document.getElementById(id);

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

const TABS = { sync: ['Sources & sync', renderSync], categories: ['Categories', renderCategories], catalog: ['Catalog', renderCatalog] };
function show(name) {
  $('tabs').replaceChildren(...Object.entries(TABS).map(([k, [label]]) => h('button', { class: k === name ? 'on' : '', onclick: () => show(k) }, label)));
  for (const k of Object.keys(TABS)) $('tab-' + k).classList.toggle('hidden', k !== name);
  TABS[name][1]($('tab-' + name));
}

// Same idea as normKey on the server: lower case, no accents.
const normTerm = (t) => t.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().trim();
const KINDS = { feed: 'Feed (JSON)', html: 'Web page (HTML)', blacknet3d: 'BlackNet3D', vyral: 'Vyral', metodo3d: 'Método 3D (90000stlfilespro)' };
const LICENSES = ['Com', 'NotCom', 'NotSet'];
const PRODUCT_TYPES = ['Llavero', 'Imán', 'Lámpara', 'Soporte', 'Articulado', 'Maceta', 'Figura'];
let pollTimer = null;

function licBadge(l) { return h('span', { class: 'badge ' + (l === 'Com' ? 'ok' : l === 'NotCom' ? 'bad' : 'warn') }, l); }

// ---------- "Show in the store": which license states the public catalog exposes ----------
async function renderShow(card) {
  card.replaceChildren(h('p', { class: 'dim' }, 'Loading...'));
  const st = await api('GET', '/api/admin/settings');
  const boxes = LICENSES.map((l) => {
    const cb = h('input', { type: 'checkbox', checked: !!st.show[l], onchange: async () => {
      cb.disabled = true;
      try { await api('PUT', '/api/admin/settings', { show: { [l]: cb.checked } }); } catch (err) { alert(err.message); }
      renderShow(card);
    } });
    return h('label', { class: 'row', style: 'gap:6px;cursor:pointer' }, cb, licBadge(l), h('span', { class: 'dim' }, (st.counts[l] || 0).toLocaleString() + ' models'));
  });
  card.replaceChildren(h('h3', {}, 'Show in the store'),
    h('p', { class: 'dim' }, 'Which license states the public catalog (/api/catalog) includes. Saved instantly. Models switched off by hand stay hidden whatever the license.'),
    h('div', { class: 'row', style: 'gap:22px' }, boxes));
}

// ---------- sources + sync ----------
async function renderSync(root) {
  root.replaceChildren(h('p', { class: 'dim' }, 'Loading...'));
  const [sources, cats] = await Promise.all([api('GET', '/api/admin/sources'), api('GET', '/api/admin/categories')]);

  const form = h('form', { class: 'row', onsubmit: async (e) => {
    e.preventDefault();
    const f = e.target;
    try {
      await api('POST', '/api/admin/sources', { name: f.name.value, url: f.url.value, kind: f.kind.value, description: f.description.value });
      renderSync(root);
    } catch (err) { alert(err.message); }
  } },
    h('input', { name: 'name', type: 'text', placeholder: 'Name', required: true }),
    h('input', { name: 'url', type: 'url', placeholder: 'https://...', required: true, size: 40 }),
    h('select', { name: 'kind', title: 'How the URL is read' }, Object.entries(KINDS).map(([k, label]) => h('option', { value: k }, label))),
    h('input', { name: 'description', type: 'text', placeholder: 'Description' }),
    h('button', { class: 'primary' }, 'Add source'));

  const picked = new Set();
  const syncSel = h('button', { disabled: true, onclick: () => startSync(progress, () => renderSync(root), false, [...picked]) }, 'Sync selected (0)');
  const refreshPick = () => { syncSel.textContent = 'Sync selected (' + picked.size + ')'; syncSel.disabled = !picked.size; };
  const pickAll = h('input', { type: 'checkbox', title: 'Select all', onchange: (e) => {
    picked.clear();
    for (const s of sources) if (e.target.checked && s.enabled) picked.add(s.id);
    document.querySelectorAll('input.srcpick').forEach((x) => { x.checked = picked.has(Number(x.dataset.id)); });
    refreshPick();
  } });
  const rows = sources.map((s) => h('tr', { class: s.enabled ? '' : 'off' },
    h('td', {}, (() => { const x = h('input', { type: 'checkbox', class: 'srcpick', disabled: !s.enabled, onchange: (e) => { if (e.target.checked) picked.add(s.id); else picked.delete(s.id); refreshPick(); } }); x.dataset.id = s.id; return x; })()),
    h('td', {}, h('b', {}, s.id)),
    h('td', {}, s.name, h('div', { class: 'dim' }, s.description)),
    h('td', { class: 'dim' }, KINDS[s.kind] || s.kind),
    h('td', {}, s.active + ' active', s.discontinued ? h('span', { class: 'badge bad' }, s.discontinued + ' discontinued') : '',
      s.unmapped ? h('span', { class: 'badge warn' }, s.unmapped + ' without category') : ''),
    h('td', { class: 'dim' }, s.lastError ? h('span', { class: 'err' }, s.lastError) : (s.lastSyncAt ? new Date(s.lastSyncAt).toLocaleString() : 'never')),
    h('td', {}, h('button', { class: 'primary', disabled: !s.enabled, title: 'Sync only this source', onclick: () => startSync(progress, () => renderSync(root), false, [s.id]) }, 'Sync'),
      h('button', { onclick: async () => { await api('PATCH', '/api/admin/sources/' + s.id, { enabled: !s.enabled }); renderSync(root); } }, s.enabled ? 'Disable' : 'Enable'),
      h('button', { class: 'danger', onclick: async () => {
        if (!confirm('Delete source "' + s.name + '" with all its models and mappings?')) return;
        try { await api('DELETE', '/api/admin/sources/' + s.id); } catch (err) {
          if (!/catalog/.test(err.message) || !confirm(err.message + '\n\nDelete them from the catalog too?')) { alert(err.message); return; }
          await api('DELETE', '/api/admin/sources/' + s.id + '?force=1');
        }
        renderSync(root);
      } }, 'Delete'))));

  const progress = h('div', { id: 'progress' });
  const tree = h('div', { id: 'srctree' });
  const syncBtn = h('button', { class: 'primary', onclick: () => startSync(progress, () => renderSync(root)) }, 'Sync all sources');
  const promoteBtn = h('button', { onclick: async () => {
    const r = await api('POST', '/api/admin/catalog/promote', {});
    alert(r.added + ' models added to the catalog, ' + r.removed + ' discontinued models removed.');
  } }, 'Update catalog (add new, remove discontinued)');

  const showCard = h('div', { class: 'card' });
  renderShow(showCard);

  root.replaceChildren(
    showCard,
    h('div', { class: 'card' }, h('h3', {}, 'Sources'),
      h('p', { class: 'dim' }, 'The number on the left is the source code used in the Vortex Code (vtx<source>-<category:03d>-<number:03d>).'),
      h('table', {}, h('tr', {}, h('th', {}, pickAll), h('th', {}, 'Code'), h('th', {}, 'Source'), h('th', {}, 'Kind'), h('th', {}, 'Models'), h('th', {}, 'Last sync'), h('th', {})), rows),
      h('div', { style: 'margin-top:12px' }, form)),
    h('div', { class: 'card' }, h('div', { class: 'row' }, syncBtn, syncSel, promoteBtn), progress),
    tree);
  for (const s of sources) tree.append(sourceBlock(s, cats));
  // if a sync is already running (page reloaded), pick it up
  const st = await api('GET', '/api/admin/sync/status');
  if (st.running) startSync(progress, () => renderSync(root), true);
}

async function startSync(box, done, attach, ids) {
  if (!attach) {
    try { await api('POST', '/api/admin/sync', ids && ids.length ? { sourceIds: ids } : {}); } catch (err) { alert(err.message); return; }
  }
  clearInterval(pollTimer);
  const tick = async () => {
    const st = await api('GET', '/api/admin/sync/status');
    box.replaceChildren(h('table', {}, h('tr', {}, h('th', {}, 'Source'), h('th', {}, 'State'), h('th', {}, 'Read'), h('th', {}, 'New'), h('th', {}, 'Back'), h('th', {}, 'Discontinued'), h('th', {}, 'No category')),
      (st.sources || []).map((p) => h('tr', {}, h('td', {}, p.sourceId + ' ' + p.name),
        h('td', {}, p.state === 'error' ? h('span', { class: 'err' }, p.error) : p.state), h('td', {}, p.fetched), h('td', {}, p.new),
        h('td', {}, p.reactivated), h('td', {}, p.discontinued), h('td', {}, p.unmapped)))));
    if (!st.running) { clearInterval(pollTimer); done(); }
  };
  pollTimer = setInterval(() => tick().catch(() => {}), 1000);
  tick();
}

// source > categories > models; models are loaded when the source is opened.
function sourceBlock(s, cats) {
  const body = h('div', {});
  const d = h('details', { class: 'card' }, h('summary', {}, h('b', {}, 'Source ' + s.id + ': ' + s.name)), body);
  d.addEventListener('toggle', async () => {
    if (!d.open || body.dataset.loaded) return;
    body.dataset.loaded = '1';
    body.append(h('p', { class: 'dim' }, 'Loading...'));
    const [catList, models] = await Promise.all([api('GET', `/api/admin/sources/${s.id}/categories`), api('GET', `/api/admin/sources/${s.id}/models`)]);
    const byCat = new Map();
    for (const m of models) { if (!byCat.has(m.categoryKey)) byCat.set(m.categoryKey, []); byCat.get(m.categoryKey).push(m); }
    const auto = h('button', { onclick: async () => {
      const r = await api('POST', '/api/admin/category-map/auto', { sourceId: s.id });
      alert(r.mapped + ' source categories mapped, ' + r.byName + ' models categorised by name, ' + r.unmapped + ' still without category.'); body.dataset.loaded = ''; body.replaceChildren(); d.open = false; d.open = true;
    } }, 'Suggest categories by keywords (only for models without category)');
    const ctx = { cats, selected: new Set(), refresh: () => {} };
    const blocks = catList.map((c) => categoryBlock(s, c, byCat.get(c.key) || [], cats, ctx));
    const found = h('span', { class: 'dim' });
    const search = h('input', { type: 'search', placeholder: 'Search models of this source...', style: 'min-width:260px' });
    const onlyUncat = h('input', { type: 'checkbox' });
    let timer = null;
    const applyFilter = () => {
      const term = normTerm(search.value);
      let n = 0; for (const b of blocks) n += b.setFilter(term, onlyUncat.checked);
      found.textContent = (term || onlyUncat.checked) ? n + ' models match' : '';
    };
    search.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(applyFilter, 300); });
    onlyUncat.addEventListener('change', applyFilter);
    // bulk assignment of a generic category to the selected models
    const bulkSel = h('select', {}, h('option', { value: '' }, '— category —'), cats.map((g) => h('option', { value: g.id }, g.code + ' · ' + g.title)));
    const bulkBtn = h('button', { class: 'primary', disabled: true }, 'Assign to selected (0)');
    const clearBtn = h('button', { onclick: () => { ctx.selected.clear(); body.querySelectorAll('input.pick').forEach((x) => { x.checked = false; }); ctx.refresh(); } }, 'Clear selection');
    const allBtn = h('button', { onclick: () => {
      for (const b of blocks) for (const m of b.shownModels()) if (!m.inCatalog) ctx.selected.add(m.id);
      body.querySelectorAll('input.pick').forEach((x) => { x.checked = ctx.selected.has(Number(x.dataset.id)); }); ctx.refresh();
    } }, 'Select all shown');
    ctx.refresh = () => { bulkBtn.textContent = 'Assign to selected (' + ctx.selected.size + ')'; bulkBtn.disabled = !ctx.selected.size || !bulkSel.value; };
    bulkSel.addEventListener('change', ctx.refresh);
    bulkBtn.addEventListener('click', async () => {
      try {
        const r = await api('POST', '/api/admin/models/categorize', { ids: [...ctx.selected], categoryId: Number(bulkSel.value) });
        alert(r.updated + ' models assigned' + (r.refused ? ', ' + r.refused + ' refused (already in the catalog)' : '') + '.');
        body.dataset.loaded = ''; body.replaceChildren(); d.open = false; d.open = true;
      } catch (err) { alert(err.message); }
    });
    body.replaceChildren(h('div', { class: 'row' }, auto, search, found),
      h('div', { class: 'row' }, h('label', {}, onlyUncat, ' Only without category'), allBtn, clearBtn, bulkSel, bulkBtn), ...blocks);
  });
  return d;
}

function categoryBlock(s, c, models, cats, ctx) {
  const sel = h('select', { onchange: async (e) => {
    if (!e.target.value) return;
    try { await api('PUT', '/api/admin/category-map', { sourceId: s.id, key: c.key, categoryId: Number(e.target.value) }); } catch (err) { alert(err.message); }
  } }, h('option', { value: '' }, c.categoryId ? '' : '— by model name / none —'),
    cats.map((g) => h('option', { value: g.id, selected: g.id === c.categoryId }, g.code + ' · ' + g.title)));
  const list = h('div', {});
  let shown = [], limit = 100;
  function renderList() {
    const more = shown.length > limit ? h('button', { onclick: () => { limit += 100; renderList(); } }, 'Show more (' + (shown.length - limit) + ' left)') : '';
    list.replaceChildren(...shown.slice(0, limit).map((m) => modelRow(m, ctx)), more);
  }
  shown = models;
  const d = h('details', {}, h('summary', {}, c.name, ' ', h('span', { class: 'dim' }, c.models + ' models'),
    c.new ? h('span', { class: 'badge ok' }, c.new + ' new') : '', c.discontinued ? h('span', { class: 'badge bad' }, c.discontinued + ' discontinued') : '',
    c.unmapped ? h('span', { class: 'badge warn' }, c.unmapped + ' without category') : ''), h('div', { class: 'row' }, 'Generic category of the whole source category: ', sel), list);
  d.addEventListener('toggle', () => { if (d.open && !list.dataset.done) { list.dataset.done = '1'; renderList(); } });
  // Filter by a normalised search term (name or code); returns how many models match. Lists render 100 at a time.
  d.setFilter = (term, onlyUncat) => {
    const active = !!term || !!onlyUncat;
    shown = active ? models.filter((m) => (!term || normTerm(m.name).includes(term) || (m.code || '').toLowerCase().includes(term)) && (!onlyUncat || !m.categoryId)) : models;
    d.hidden = active && shown.length === 0;
    limit = 100;
    if (active) { d.open = shown.length > 0; list.dataset.done = '1'; renderList(); } else if (list.dataset.done) { renderList(); }
    return shown.length;
  };
  d.shownModels = () => shown;
  return d;
}

function typeSelect(m, onChange) {
  const opts = PRODUCT_TYPES.includes(m.productType) || !m.productType ? PRODUCT_TYPES : [...PRODUCT_TYPES, m.productType];
  return h('select', { title: 'Product type (format)', onchange: async (e) => {
    try { await api('PATCH', '/api/admin/models/' + m.id, { productType: e.target.value }); if (onChange) onChange(e.target.value); } catch (err) { alert(err.message); }
  } }, h('option', { value: '' }, '— type —'), opts.map((t) => h('option', { value: t, selected: t === m.productType }, t)));
}

function modelRow(m, ctx) {
  const lic = h('select', { onchange: async (e) => { try { await api('PATCH', '/api/admin/models/' + m.id, { license: e.target.value }); } catch (err) { alert(err.message); } } },
    LICENSES.map((l) => h('option', { value: l, selected: l === m.license }, l)));
  const en = h('input', { type: 'checkbox', checked: m.enabled, title: 'Enabled (manual; wins over the license)', onchange: async (e) => {
    try { await api('PATCH', '/api/admin/models/' + m.id, { enabled: e.target.checked }); row.classList.toggle('off', !e.target.checked); } catch (err) { alert(err.message); e.target.checked = !e.target.checked; }
  } });
  const pick = h('input', { type: 'checkbox', class: 'pick', title: 'Select for bulk category', disabled: m.inCatalog, checked: !!(ctx && ctx.selected.has(m.id)), onchange: (e) => {
    if (e.target.checked) ctx.selected.add(m.id); else ctx.selected.delete(m.id); ctx.refresh();
  } });
  pick.dataset.id = m.id;
  const catSel = h('select', { title: m.inCatalog ? 'In the catalog: its code cannot change' : 'Generic category (set by hand: locked against keyword rules)', disabled: m.inCatalog, onchange: async (e) => {
    if (!e.target.value) return;
    try { await api('PATCH', '/api/admin/models/' + m.id, { categoryId: Number(e.target.value) }); } catch (err) { alert(err.message); }
  } }, h('option', { value: '' }, '— category —'), ctx.cats.map((g) => h('option', { value: g.id, selected: g.id === m.categoryId }, g.code + ' · ' + g.title)));
  const row = h('div', { class: 'model' + (m.enabled ? '' : ' off') + (m.new ? ' isnew' : '') + (m.status === 'discontinued' ? ' gone' : '') },
    h('div', { class: 'row' }, pick, m.imageUrl ? h('img', { src: m.imageUrl, loading: 'lazy', width: 48, height: 48, referrerPolicy: 'no-referrer' }) : h('span', {})),
    h('div', {}, h('b', {}, m.name), ' ', h('span', { class: 'dim' }, m.code || '(no code yet)'),
      m.categoryTitle ? h('span', { class: 'badge' }, m.categoryTitle + (m.categoryLocked ? ' 🔒' : '')) : h('span', { class: 'badge warn' }, 'no category'),
      (m.tags || []).map((t) => h('span', { class: 'badge' }, '#' + t)),
      m.status === 'discontinued' ? h('span', { class: 'badge bad' }, 'Discontinued') : '', m.inCatalog ? h('span', { class: 'badge ok' }, 'in catalog') : '',
      h('div', { class: 'dim' }, m.licenseEvidence, ' ', m.stlUrl ? h('a', { href: m.stlUrl, target: '_blank', rel: 'noopener noreferrer' }, 'STL link') : 'no STL link')),
    h('div', { class: 'row' }, en, catSel, typeSelect(m), lic));
  return row;
}

// ---------- generic categories ----------
async function renderCategories(root) {
  const cats = await api('GET', '/api/admin/categories');
  const form = h('form', { class: 'row', onsubmit: async (e) => {
    e.preventDefault();
    try { await api('POST', '/api/admin/categories', { title: e.target.title.value }); renderCategories(root); } catch (err) { alert(err.message); }
  } }, h('input', { name: 'title', type: 'text', placeholder: 'New generic category', required: true }), h('button', { class: 'primary' }, 'Create'));
  root.replaceChildren(h('div', { class: 'card' }, h('h3', {}, 'Generic categories'),
    h('p', { class: 'dim' }, 'Category = theme (fixed list). Its code is the middle part of the Vortex Code. The product type (Llavero, Lámpara...) and the tags are separate and never part of the code. Several source categories can map to one category.'),
    h('table', {}, h('tr', {}, h('th', {}, 'Code'), h('th', {}, 'Title'), h('th', {}, 'Models numbered'), h('th', {}, 'Enabled')),
      cats.map((c) => h('tr', { class: c.enabled ? '' : 'off' }, h('td', {}, c.code), h('td', {}, c.title), h('td', {}, c.models),
        h('td', {}, h('input', { type: 'checkbox', checked: c.enabled, onchange: async (e) => { try { await api('PATCH', '/api/admin/categories/' + c.id, { enabled: e.target.checked }); e.target.closest('tr').classList.toggle('off', !e.target.checked); } catch (err) { alert(err.message); e.target.checked = !e.target.checked; } } }))))), h('div', { style: 'margin-top:12px' }, form)));
}

// ---------- catalog ----------
// The catalog is big: the server filters, searches (ILIKE) and pages it; the UI only holds one page.
async function renderCatalog(root) {
  const st = { q: '', category: '', type: '', license: '', status: '', page: 1, pageSize: 50 };
  const preview = h('img', { class: 'preview', referrerPolicy: 'no-referrer', alt: '' });
  document.body.querySelectorAll('img.preview').forEach((x) => x.remove());
  document.body.append(preview);
  const body = h('tbody', {});
  body.addEventListener('mouseover', (e) => { const i = e.target.closest('img.thumb'); if (!i) return; preview.src = i.src; preview.style.display = 'block'; });
  body.addEventListener('mousemove', (e) => { if (preview.style.display !== 'block') return; const x = e.clientX + 24, y = Math.min(e.clientY - 20, window.innerHeight - 340); preview.style.left = (x + 320 > window.innerWidth ? e.clientX - 344 : x) + 'px'; preview.style.top = Math.max(8, y) + 'px'; });
  body.addEventListener('mouseout', (e) => { if (e.target.closest('img.thumb')) preview.style.display = 'none'; });
  const count = h('h3', {});
  const pager = h('div', { class: 'row' });
  const search = h('input', { type: 'search', placeholder: 'Search name, code, tag...', style: 'min-width:260px' });
  const catSel = h('select', {});
  const typeSel = h('select', {});
  let timer = null;
  search.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => { st.q = search.value; st.page = 1; load(); }, 300); });
  catSel.addEventListener('change', () => { st.category = catSel.value; st.page = 1; load(); });
  typeSel.addEventListener('change', () => { st.type = typeSel.value; st.page = 1; load(); });
  const licSel = h('select', {}, h('option', { value: '' }, 'All licenses'), LICENSES.map((l) => h('option', { value: l }, l)));
  const statusSel = h('select', {}, h('option', { value: '' }, 'Any status'), h('option', { value: 'active' }, 'Active'), h('option', { value: 'discontinued' }, 'Discontinued'));
  const sizeSel = h('select', {}, [25, 50, 100].map((n) => h('option', { value: n, selected: n === 50 }, n + ' per page')));
  licSel.addEventListener('change', () => { st.license = licSel.value; st.page = 1; load(); });
  statusSel.addEventListener('change', () => { st.status = statusSel.value; st.page = 1; load(); });
  sizeSel.addEventListener('change', () => { st.pageSize = Number(sizeSel.value); st.page = 1; load(); });
  let filtersFilled = false;
  async function load() {
    const qs = new URLSearchParams({ q: st.q, category: st.category, type: st.type, license: st.license, status: st.status, page: st.page, pageSize: st.pageSize });
    const d = await api('GET', '/api/admin/catalog?' + qs);
    if (!filtersFilled) {
      filtersFilled = true;
      catSel.replaceChildren(h('option', { value: '' }, 'All categories'), ...d.categories.map((c) => h('option', { value: c.code }, c.code + ' · ' + c.title)));
      typeSel.replaceChildren(h('option', { value: '' }, 'All types'), ...d.types.map((t) => h('option', { value: t }, t)));
    }
    const pages = Math.max(1, Math.ceil(d.total / d.pageSize));
    count.textContent = 'Catalog (' + d.total + ' models' + (d.total ? ', showing ' + ((d.page - 1) * d.pageSize + 1) + '-' + Math.min(d.total, d.page * d.pageSize) : '') + ')';
    pager.replaceChildren(
      h('button', { disabled: d.page <= 1, onclick: () => { st.page--; load(); } }, '‹ Prev'),
      h('span', { class: 'dim' }, ' page ' + d.page + ' of ' + pages + ' '),
      h('button', { disabled: d.page >= pages, onclick: () => { st.page++; load(); } }, 'Next ›'));
    body.replaceChildren(...d.rows.map((r) => h('tr', { class: (r.status === 'discontinued' ? 'gone ' : '') + (r.enabled && r.modelEnabled && r.categoryEnabled ? '' : 'off') },
      h('td', {}, r.imageUrl ? h('img', { class: 'thumb', src: r.imageUrl, loading: 'lazy', width: 56, height: 56, referrerPolicy: 'no-referrer', style: 'border-radius:6px;object-fit:cover' }) : ''),
      h('td', { class: 'code' }, r.code), h('td', {}, r.name), h('td', {}, r.category),
      h('td', {}, r.productType || ''), h('td', {}, (r.tags || []).map((t) => h('span', { class: 'badge' }, '#' + t))), h('td', {}, r.source),
      h('td', {}, licBadge(r.license)),
      h('td', {}, r.visible ? h('span', { class: 'badge ok' }, 'On site') : h('span', { class: 'badge', title: 'Not shown on the public site' }, r.status === 'discontinued' ? 'Discontinued' : !(r.enabled && r.modelEnabled && r.categoryEnabled) ? 'Disabled' : 'License ' + r.license)),
      h('td', { class: 'nowrap' }, r.stlUrl ? h('a', { class: 'btn', href: r.stlUrl, target: '_blank', rel: 'noopener noreferrer', download: '', title: 'Download the STL (the source site needs your login in this browser)' }, 'STL')
        : h('button', { disabled: true, title: 'No STL link' }, 'STL'),
        ' ', r.pageUrl ? h('a', { href: r.pageUrl, target: '_blank', rel: 'noopener noreferrer', title: 'Source page' }, 'Page') : ''),
      h('td', {}, h('input', { type: 'checkbox', checked: r.enabled, onchange: (e) => api('PATCH', '/api/admin/catalog/' + encodeURIComponent(r.code), { enabled: e.target.checked }) })))));
  }
  root.replaceChildren(h('div', { class: 'card' }, count,
    h('p', { class: 'dim' }, 'The site shows only models that are enabled (model, category and catalog row) with license Com; the enabled switches win over the license. The Site column says if it is public and why not; dimmed rows are disabled or discontinued.'),
    h('div', { class: 'row' }, search, catSel, typeSel, licSel, statusSel, sizeSel), pager,
    h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, ''), h('th', {}, 'Code'), h('th', {}, 'Name'), h('th', {}, 'Category'), h('th', {}, 'Type'), h('th', {}, 'Tags'), h('th', {}, 'Source'), h('th', {}, 'License'), h('th', {}, 'Site'), h('th', {}, 'STL / Page'), h('th', {}, 'On'))), body)));
  await load();
}

start();
