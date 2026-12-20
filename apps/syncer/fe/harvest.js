/* Vortex Syncer harvester. Runs as a bookmarklet INSIDE the logged-in source site (e.g. the members area),
   because a page cannot read another site's logged-in content. It lists the categories, lets you pick
   some or all, reads the models of each one, downloads their images and builds a ZIP:
       <category>/<model>/info.json + img-01.jpg ... (+ model.stl if "include STL" is on)
   Load that ZIP in Vortex Syncer ("Load zip"). Credentials and cookies never leave the browser.
   The selectors below are the only site-specific part: adjust CONFIG if the site's markup changes. */
(() => {
  if (document.getElementById('vtx-harvest')) return;
  const CONFIG = {
    // Categories: links one path level below the page you are on (e.g. /es/membros/<category>).
    categoryLinks: (doc, base) => linksBelow(doc, base),
    // Models: links one level below the category page.
    modelLinks: (doc, base) => linksBelow(doc, base),
    title: (doc) => (doc.querySelector('h1')?.textContent || meta(doc, 'og:title') || '').trim(),
    description: (doc) => (meta(doc, 'og:description') || meta(doc, 'description') || '').trim(),
    images: (doc, url) => {
      const set = new Set();
      const add = (u) => { try { const a = new URL(u, url); if (/^https?:$/.test(a.protocol) && !/\.svg(\?|$)/i.test(a.pathname)) set.add(a.href); } catch { /* ignore */ } };
      add(meta(doc, 'og:image'));
      doc.querySelectorAll('main img, article img, img').forEach((i) => {
        const w = parseInt(i.getAttribute('width') || '0', 10);
        if (w && w < 120) return;
        add(i.currentSrc || i.getAttribute('src'));
      });
      return [...set].filter(Boolean);
    },
    stl: (doc, url) => {
      const a = [...doc.querySelectorAll('a[href]')].find((x) => /\.stl(\?|$)/i.test(x.getAttribute('href')));
      return a ? new URL(a.getAttribute('href'), url).href : '';
    },
  };

  const meta = (doc, n) => doc.querySelector(`meta[property="${n}"],meta[name="${n}"]`)?.content || '';
  const slug = (s) => (s || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'x';
  const trim = (p) => p.replace(/\/+$/, '');
  function linksBelow(doc, base) {
    const root = new URL(base), out = new Map();
    doc.querySelectorAll('a[href]').forEach((a) => {
      let u; try { u = new URL(a.getAttribute('href'), base); } catch { return; }
      if (u.origin !== root.origin) return;
      const p = trim(u.pathname), r = trim(root.pathname);
      if (!p.startsWith(r + '/')) return;
      if (p.slice(r.length + 1).split('/').length !== 1) return;
      u.hash = ''; u.search = '';
      if (!out.has(u.href)) out.set(u.href, (a.textContent || '').trim().replace(/\s+/g, ' ') || p.split('/').pop());
    });
    return [...out].map(([href, name]) => ({ href, name }));
  }
  async function getDoc(url) {
    const r = await fetch(url, { credentials: 'include' });
    if (!r.ok) throw new Error('HTTP ' + r.status + ' ' + url);
    return new DOMParser().parseFromString(await r.text(), 'text/html');
  }
  async function pages(url) {              // follows rel=next pagination
    const docs = []; const seen = new Set();
    while (url && !seen.has(url) && docs.length < 30) {
      seen.add(url);
      const d = await getDoc(url); docs.push([d, url]);
      const n = d.querySelector('a[rel="next"]'); url = n ? new URL(n.getAttribute('href'), url).href : '';
    }
    return docs;
  }

  // ---- minimal ZIP writer (store, no compression, no zip64: keep it under ~4 GB) ----
  const CRC = (() => { const t = new Uint32Array(256); for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; t[n] = c >>> 0; } return t; })();
  const crc32 = (b) => { let c = 0xffffffff; for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8); return (c ^ 0xffffffff) >>> 0; };
  async function makeZip(entries) {
    const enc = new TextEncoder(), parts = [], central = []; let off = 0;
    for (const { path, blob } of entries) {
      const name = enc.encode(path), data = new Uint8Array(await blob.arrayBuffer()), crc = crc32(data);
      const lh = new DataView(new ArrayBuffer(30));
      lh.setUint32(0, 0x04034b50, true); lh.setUint16(4, 20, true); lh.setUint16(6, 0x0800, true);
      lh.setUint32(14, crc, true); lh.setUint32(18, data.length, true); lh.setUint32(22, data.length, true); lh.setUint16(26, name.length, true);
      parts.push(lh, name, data);
      const ch = new DataView(new ArrayBuffer(46));
      ch.setUint32(0, 0x02014b50, true); ch.setUint16(4, 20, true); ch.setUint16(6, 20, true); ch.setUint16(8, 0x0800, true);
      ch.setUint32(16, crc, true); ch.setUint32(20, data.length, true); ch.setUint32(24, data.length, true); ch.setUint16(28, name.length, true); ch.setUint32(42, off, true);
      central.push(ch, name);
      off += 30 + name.length + data.length;
    }
    const csize = central.reduce((s, p) => s + (p.byteLength ?? p.length), 0);
    const end = new DataView(new ArrayBuffer(22));
    end.setUint32(0, 0x06054b50, true); end.setUint16(8, entries.length, true); end.setUint16(10, entries.length, true); end.setUint32(12, csize, true); end.setUint32(16, off, true);
    return new Blob([...parts, ...central, end], { type: 'application/zip' });
  }

  // ---- UI ----
  const box = document.createElement('div');
  box.id = 'vtx-harvest';
  box.style.cssText = 'position:fixed;top:16px;right:16px;z-index:2147483647;width:380px;max-height:86vh;overflow:auto;background:#1b1033;color:#fff;font:14px system-ui,sans-serif;border-radius:12px;padding:14px;box-shadow:0 10px 40px #000a';
  document.body.append(box);
  const el = (t, a = {}, ...k) => { const e = document.createElement(t); for (const [x, v] of Object.entries(a)) x === 'style' ? (e.style.cssText = v) : x.startsWith('on') ? e.addEventListener(x.slice(2), v) : (e[x] = v); e.append(...k); return e; };
  const btn = (txt, fn, primary) => el('button', { onclick: fn, style: `cursor:pointer;border-radius:8px;padding:7px 12px;border:1px solid #ffffff55;margin:2px 4px 2px 0;color:#fff;background:${primary ? 'linear-gradient(90deg,#25b7c4,#5b3fb3)' : 'transparent'}` }, txt);
  const status = el('div', { style: 'margin:8px 0;color:#d9d2f5;white-space:pre-wrap' });
  const list = el('div', { style: 'margin:8px 0' });
  const stlBox = el('input', { type: 'checkbox' });
  let cats = [];
  const say = (t) => { status.textContent = t; };

  const close = btn('✕', () => box.remove());
  close.style.cssText += ';position:absolute;top:8px;right:8px;padding:2px 8px';
  box.append(close, el('b', {}, 'Vortex Syncer · Read data'), status, list,
    el('label', {}, stlBox, ' Include STL files (large: lots of memory)'), el('br'));

  const listBtn = btn('List categories', () => {
    cats = CONFIG.categoryLinks(document, location.href);
    list.replaceChildren();
    if (!cats.length) { say('No categories found on this page. Open the members page (the one that lists the categories) and try again, or use "Copy diagnostic".'); return; }
    const all = el('input', { type: 'checkbox', checked: true, onchange: () => cats.forEach((c) => (c.cb.checked = all.checked)) });
    list.append(el('label', { style: 'display:block;font-weight:700' }, all, ' Select all (' + cats.length + ')'));
    cats.forEach((c) => { c.cb = el('input', { type: 'checkbox', checked: true }); list.append(el('label', { style: 'display:block' }, c.cb, ' ' + c.name)); });
    say(cats.length + ' categories found. Choose and press Read.');
  }, false);

  const readBtn = btn('Read', async () => {
    const chosen = cats.filter((c) => c.cb?.checked);
    if (!chosen.length) { say('Choose at least one category.'); return; }
    readBtn.disabled = true;
    const entries = [], problems = []; let nModels = 0;
    try {
      for (const cat of chosen) {
        const cslug = slug(cat.name);
        say(`Category ${cat.name}: listing models…`);
        const models = new Map();
        for (const [d, u] of await pages(cat.href)) CONFIG.modelLinks(d, u).forEach((m) => models.set(m.href, m));
        const todo = [...models.values()];
        const used = new Set();
        let next = 0;
        await Promise.all(Array.from({ length: 3 }, async () => {
          while (next < todo.length) {
            const m = todo[next++];
            try {
              const doc = await getDoc(m.href);
              const title = CONFIG.title(doc) || m.name;
              let folder = slug(title), n = 2; while (used.has(folder)) folder = slug(title) + '-' + n++;
              used.add(folder);
              const base = `${cslug}/${folder}/`;
              const info = { category: cat.name, title, description: CONFIG.description(doc), source: m.href };
              let k = 0;
              for (const src of CONFIG.images(doc, m.href)) {
                try {
                  const r = await fetch(src, { credentials: 'include' });
                  if (!r.ok) throw new Error('HTTP ' + r.status);
                  const b = await r.blob();
                  if (!/^image\//.test(b.type)) throw new Error('not an image');
                  const ext = ({ 'image/jpeg': 'jpg', 'image/png': 'png', 'image/webp': 'webp', 'image/gif': 'gif' })[b.type] || 'jpg';
                  entries.push({ path: `${base}img-${String(++k).padStart(2, '0')}.${ext}`, blob: b });
                } catch (e) { problems.push(`${title}: image ${src} (${e.message})`); }
              }
              const stl = stlBox.checked ? CONFIG.stl(doc, m.href) : '';
              if (stl) {
                try {
                  const r = await fetch(stl, { credentials: 'include' });
                  if (!r.ok) throw new Error('HTTP ' + r.status);
                  entries.push({ path: `${base}${folder}.stl`, blob: await r.blob() });
                  info.stl = `${folder}.stl`;
                } catch (e) { problems.push(`${title}: STL (${e.message})`); }
              }
              entries.push({ path: base + 'info.json', blob: new Blob([JSON.stringify(info, null, 2)], { type: 'application/json' }) });
              nModels++;
              say(`Category ${cat.name}: ${next}/${todo.length} models · ${nModels} in total`);
            } catch (e) { problems.push(`${m.name}: ${e.message}`); }
          }
        }));
      }
      say('Building the zip…');
      const zip = await makeZip(entries);
      const a = el('a', { href: URL.createObjectURL(zip), download: 'vortex-catalog.zip' });
      document.body.append(a); a.click(); a.remove();
      say(`Done: ${nModels} models in the zip (${Math.round(zip.size / 1048576)} MB).` + (problems.length ? `\n${problems.length} problems:\n` + problems.slice(0, 15).join('\n') : ''));
    } catch (e) { say('Error: ' + e.message); }
    readBtn.disabled = false;
  }, true);

  const diag = btn('Copy diagnostic', async () => {
    const links = [...document.querySelectorAll('a[href]')].slice(0, 120).map((a) => `${a.getAttribute('href')}  |  ${(a.textContent || '').trim().slice(0, 40)}`);
    const t = `URL: ${location.href}\nTitle: ${document.title}\nLinks (${links.length}):\n` + links.join('\n');
    try { await navigator.clipboard.writeText(t); say('Diagnostic copied. Paste it into the chat (it contains no cookies).'); } catch { say(t.slice(0, 1500)); }
  }, false);

  box.append(listBtn, readBtn, diag);
  say('Open the page that lists the categories, then press "List categories".');
})();
