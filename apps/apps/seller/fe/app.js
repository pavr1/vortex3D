/* Vortex Seller · front end. Todo el catálogo viene de la API (/api/v1). Sin datos incrustados. */
(function(){'use strict';
const API='/api/v1';
const qs=s=>document.querySelector(s);
const fmt=n=>'₡'+Math.round(n).toLocaleString('en-US');
const esc=s=>String(s==null?'':s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const shuffle=a=>{a=a.slice();for(let i=a.length-1;i>0;i--){const j=Math.floor(Math.random()*(i+1));[a[i],a[j]]=[a[j],a[i]];}return a;};
const debounce=(f,ms)=>{let t;return(...a)=>{clearTimeout(t);t=setTimeout(()=>f(...a),ms);};};

async function api(path,opts){
  const r=await fetch(API+path,Object.assign({headers:{'Accept':'application/json','Content-Type':'application/json'}},opts));
  if(!r.ok){const e=new Error('API '+r.status);e.status=r.status;try{e.detail=(await r.json()).error}catch(_){}throw e;}
  return r.json();
}
const jstr=v=>typeof v==='string'?v:JSON.stringify(v);

let SET={whatsapp:'50661033136',free_shipping_min:8000,brand:'Vertex 3D'};
let CATS=[], cat=null;
const P={};                       // caché de modelos por código
let LIST=[], total=0, loading=false, seq=0, done=false, PAGE=24;
const FILTERS=[['todos','Todos',''],['art','Articulados','articulado'],['flex','Flexibles','flexible'],['bebe','Bebé','bebé']];
let filter='todos';
let cart={}, who='', quote=null, quoteErr=false;
try{const s=JSON.parse(localStorage.getItem('vx-cart')||'{}');for(const k in s) if(s[k]>0) cart[k]=Math.min(99,s[k]|0);}catch(e){}
try{who=localStorage.getItem('vx-name')||''}catch(e){}

const remember=ps=>ps.forEach(p=>{P[p.code]=p;});
const catOf=p=>CATS.find(c=>c.slug===p.category)||{tiers:[],made_to_order:false,lead_days:0,name:''};
const isMTO=p=>!!p.made_to_order;
const title=p=>isMTO(p)?`${p.title||'Litofanía'} ${p.size_label}`.trim():p.name;
const count=()=>Object.values(cart).reduce((a,b)=>a+b,0);
const save=()=>{try{localStorage.setItem('vx-cart',JSON.stringify(cart))}catch(e){}};
const WA=()=>String(SET.whatsapp).replace(/\D/g,'');
const FREE=()=>Number(SET.free_shipping_min)||8000;

function setQty(code,q){ if(q<=0) delete cart[code]; else cart[code]=Math.min(q,99); save(); renderCards(); renderCart(); requestQuote(); }

/* ---------- cotización (los precios los calcula el servidor) ---------- */
let qTimer=null,qSeq=0;
function requestQuote(){
  clearTimeout(qTimer);
  const items=Object.entries(cart).map(([code,qty])=>({code,qty}));
  if(!items.length){quote=null;quoteErr=false;qSeq++;renderCart();return;}
  qTimer=setTimeout(async()=>{
    const my=++qSeq;
    try{const q=await api('/quote',{method:'POST',body:JSON.stringify({items})}); if(my===qSeq){quote=q;quoteErr=false;renderCart();}}
    catch(e){ if(my===qSeq){quote=null;quoteErr=true;renderCart();} }
  },150);
}
const qLine=code=>quote&&quote.lines.find(l=>l.code===code);

/* ---------- vistas ---------- */
function swatches(p){
  if(!p.colors||!p.colors.length) return '';
  return '<div class="sw" title="Colores">'+p.colors.map(c=>`<i style="background:${esc(c)}"></i>`).join('')+`<em>${p.colors.length} ${p.colors.length>1?'colores':'color'}</em></div>`;
}
function cardHTML(p){
  const q=cart[p.code]||0, c=catOf(p);
  const act=q?`<span class="step"><button data-dec="${esc(p.code)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(p.code)}" aria-label="Agregar uno">+</button></span>`
              :`<button class="add" data-inc="${esc(p.code)}">Agregar</button>`;
  if(isMTO(p)) return `<article class="card lito"><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}"><img src="${esc(p.image)}" alt="${esc(p.name)}" loading="lazy" width="600" height="600"><span class="tag">Hecha a pedido</span>${p.illustrative?'<span class="tag2">Imagen ilustrativa</span>':''}</button>
  <div class="body"><h3>${esc(title(p))}</h3><span class="code">${esc(p.code)} · mínimo ${p.lead_days} días</span>
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b><small>con tu foto</small></div>${act}</div></div></article>`;
  const from=c.from_price&&c.from_price<p.price?`<small>desde ${fmt(c.from_price)} c/u</small>`:'';
  return `<article class="card"><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}"><img src="${esc(p.image)}" alt="${esc(p.name)}" loading="lazy" width="600" height="600"></button>
  <div class="body"><h3>${esc(p.name)}</h3><span class="code">${esc(p.code)}</span>${swatches(p)}
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b>${from}</div>${act}</div></div></article>`;
}
function renderCards(){
  qs('#cards').innerHTML=LIST.map(cardHTML).join('');
  qs('#empty').hidden=LIST.length>0||loading;
  if(cat&&!cat.made_to_order) qs('#count').textContent=loading&&!LIST.length?'Cargando…':`${LIST.length} de ${total} modelos`;
}
function renderChips(){
  qs('#chips').innerHTML=FILTERS.map(f=>`<button class="chip" type="button" data-f="${f[0]}" aria-pressed="${f[0]===filter}">${f[1]}</button>`).join('');
}
const searchText=()=>{const t=qs('#q').value.trim();const f=FILTERS.find(x=>x[0]===filter)[2];return [t,f].filter(Boolean).join(' ');};

async function loadPage(reset){
  if(!cat) return;
  if(reset){seq++;LIST=[];total=0;done=false;}
  if(loading&&!reset||done) return;
  const my=seq; loading=true;
  const sort=qs('#sort').value==='za'?'name_desc':'name';
  const q=new URLSearchParams({category:cat.slug,limit:cat.made_to_order?100:PAGE,offset:LIST.length,sort});
  const t=searchText(); if(t) q.set('q',t);
  try{
    const r=await api('/products?'+q);
    if(my!==seq) return;
    remember(r.items); LIST=LIST.concat(r.items); total=r.total; done=LIST.length>=total||!r.items.length;
    qs('#err').hidden=true;
  }catch(e){ if(my===seq){qs('#err').hidden=false;} }
  finally{ if(my===seq){loading=false;renderCards();} }
}
const reload=debounce(()=>loadPage(true),250);

function tiersHTML(c){
  const t=c.tiers; if(!t.length) return '';
  const noun=c.name.toLowerCase().replace(/s$/,'');
  const rows=t.map((x,i)=>{const nx=t[i+1];
    const lbl=!nx?`${x.min_qty} o más, cada uno`:(x.min_qty===1?`1 ${noun}`:(x.min_qty+1===nx.min_qty?`${x.min_qty}, cada uno`:`${x.min_qty} a ${nx.min_qty-1}, cada uno`));
    return `<div class="tier"><b class="num">${fmt(x.unit_price)}</b><span>${esc(lbl)}</span></div>`;}).join('');
  return `<h2>${esc(c.name)}: mientras más pedís, menos pagás</h2>${rows}`;
}
function route(){
  const h=location.hash.replace('#',''); const c=CATS.find(x=>x.slug===h);
  cat=c||null; LIST=[]; seq++;
  qs('#viewHome').hidden=!!c; qs('#viewCat').hidden=!c;
  if(c){
    qs('#catTitle').textContent=c.name; filter='todos'; qs('#q').value='';
    const mto=c.made_to_order;
    qs('#llTop').hidden=mto||!c.tiers.length; qs('#llTools').hidden=mto; qs('#litoTop').hidden=!mto; qs('#litoSteps').hidden=!mto;
    qs('#tiers').innerHTML=tiersHTML(c);
    if(mto){
      qs('#litoNote').innerHTML=`<b class="t">Hecha a pedido con tu foto</b><span>${esc(c.notice||'')} Si la necesitás para una fecha especial, escribinos con tiempo.</span>`;
      document.querySelectorAll('[data-lead]').forEach(e=>e.textContent=`mínimo ${c.lead_days} días`);
      buildGallery(c);
    }
    renderChips(); renderCards(); loadPage(true);
  }
  window.scrollTo(0,0);
}
function buildGallery(c){
  qs('#gal').innerHTML=c.media.map((m,i)=>`<button type="button" data-zoom="${esc(m.path)}" aria-label="Ampliar ejemplo ${i+1}"><img src="${esc(m.path)}" alt="${esc(m.caption)} ${i+1}" loading="lazy"></button>`).join('');
}
async function buildCats(){
  const mos=await Promise.all(CATS.map(async c=>{
    if(c.media.length) return shuffle(c.media.map(m=>m.path)).slice(0,4);
    try{const r=await api('/products?'+new URLSearchParams({category:c.slug,sort:'random',limit:4}));remember(r.items);return r.items.map(p=>p.image);}catch(e){return [];}
  }));
  qs('#cats').innerHTML=CATS.map((c,i)=>{
    const line=c.made_to_order?`Con tu foto · desde <span class="num">${fmt(c.from_price)}</span> · mínimo ${c.lead_days} días`:`${c.count} modelos · desde <span class="num">${fmt(c.from_price)}</span> c/u`;
    return `<a class="cat" href="#${esc(c.slug)}"><div class="mosaic">${mos[i].map(s=>`<img src="${esc(s)}" alt="" loading="lazy">`).join('')}</div><div class="cb"><div><h2>${esc(c.name)}</h2><p>${line}</p></div><span class="go">Ver</span></div></a>`;
  }).join('');
}
async function buildMarquee(){
  let items=[];
  try{
    const ll=CATS.find(c=>!c.made_to_order), mto=CATS.filter(c=>c.made_to_order);
    const r=await api('/products?'+new URLSearchParams({category:ll?ll.slug:'',sort:'random',limit:17}));
    remember(r.items);
    items=r.items.map(p=>({img:p.image,label:p.name.replace(/^Llavero (de )?/,''),a:`data-open="${esc(p.code)}"`,n:p.name}));
    mto.forEach(c=>shuffle(c.media).slice(0,3).forEach(m=>items.push({img:m.path,label:'Litofanía con tu foto',a:`data-go="${esc(c.slug)}"`,n:c.name})));
    items=shuffle(items);
  }catch(e){return;}
  const grp=h=>'<div class="grp"'+(h?' aria-hidden="true"':'')+'>'+items.map(p=>`<button class="mi" type="button" ${p.a}${h?' tabindex="-1"':''} aria-label="Ver ${esc(p.n)}"><img src="${esc(p.img)}" alt="" width="128" height="128"><span>${esc(p.label)}</span></button>`).join('')+'</div>';
  qs('#track').innerHTML=grp(false)+grp(true);
}

/* ---------- detalle ---------- */
function openDetail(code){
  const p=P[code]; if(!p) return;
  const q=cart[code]||0, c=catOf(p), d=qs('#dlg');
  const tierTxt=c.tiers.length>1?c.tiers.map(t=>t.min_qty===1?`1 · ${fmt(t.unit_price)}`:`${fmt(t.unit_price)} c/u desde ${t.min_qty}`).join(' · '):'';
  d.innerHTML=`<div style="position:relative"><button class="close" data-close type="button" aria-label="Cerrar">✕</button><div class="det"><div class="pic"><img src="${esc(p.image)}" alt="${esc(p.name)}"></div>
  <div class="info"><span class="code">${esc(p.code)}</span><h2>${esc(title(p))}</h2>${swatches(p)}
  ${isMTO(p)?`<ul class="facts">${(p.facts.length?p.facts:[p.description,'Hecha a pedido: mínimo '+p.lead_days+' días']).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>${p.illustrative?'<p class="hint">Imagen ilustrativa: el resultado depende de tu foto.</p>':''}
  <div class="price"><b class="num">${fmt(p.price)}</b><small>Después de pedir, mandanos tu foto por WhatsApp</small></div>`
  :`<ul class="facts"><li>${esc(p.description)}</li><li>Acabado limpio, sin pintar a mano</li></ul>
  <div class="price"><b class="num">${fmt(p.price)}</b><small>${esc(tierTxt)}</small></div>`}
  <div class="row">${q?`<span class="step"><button data-dec="${esc(code)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(code)}" aria-label="Agregar uno">+</button></span>`:`<button class="add" data-inc="${esc(code)}">Agregar a mi pedido</button>`}<button class="ghost" data-close data-cart type="button">Ver mi pedido</button></div>
  <div id="sim"></div></div></div></div>`;
  d.dataset.code=code; if(!d.open) d.showModal();
  api('/products/'+encodeURIComponent(code)+'/similar?limit=4').then(r=>{
    if(d.dataset.code!==code||!r.items.length) return; remember(r.items);
    const el=qs('#sim'); if(el) el.innerHTML='<p class="hint" style="margin:14px 0 6px">También te pueden gustar</p><div style="display:flex;gap:8px">'+r.items.map(s=>`<button type="button" data-open="${esc(s.code)}" aria-label="Ver ${esc(s.name)}" style="all:unset;cursor:pointer;flex:1;min-width:0"><img src="${esc(s.image)}" alt="${esc(s.name)}" loading="lazy" style="width:100%;aspect-ratio:1;object-fit:cover;border-radius:12px"></button>`).join('')+'</div>';
  }).catch(()=>{});
}
function openZoom(path){
  const d=qs('#dlg'); d.dataset.code='';
  d.innerHTML=`<div style="position:relative"><button class="close" data-close type="button" aria-label="Cerrar">✕</button><img src="${esc(path)}" alt="Ejemplo de litofanía encendida" style="width:100%;max-height:86vh;object-fit:contain;background:#130e2a;border-radius:18px"></div>`;
  if(!d.open) d.showModal();
}

/* ---------- carrito ---------- */
function message(){
  const lines=(quote?quote.lines:[]).map(l=>`- ${l.qty} x ${l.name} (${l.code}) = ${fmt(l.total)}`);
  const sub=quote?quote.subtotal:0;
  let m=`Hola ${SET.brand||'Vertex 3D'}, quiero hacer este pedido:\n`+lines.join('\n')+`\n\nTotal: ${fmt(sub)}`;
  m+=quote&&quote.free_shipping?' (envío gratis)':' (más envío)';
  if(quote&&quote.made_to_order) m+='\n\nLa litofanía es personalizada, te mando la foto por este chat.';
  if(who.trim()) m+='\nMi nombre: '+who.trim();
  return m;
}
function nextTierHint(){
  const per={}; Object.entries(cart).forEach(([c,q])=>{const p=P[c]; if(p) per[p.category]=(per[p.category]||0)+q;});
  for(const slug in per){const c=CATS.find(x=>x.slug===slug); if(!c||c.tiers.length<2) continue;
    const nx=c.tiers.find(t=>t.min_qty>per[slug]); if(nx) return `${c.name}: con ${nx.min_qty-per[slug]} más, cada uno baja a ${fmt(nx.unit_price)}.`;}
  return '';
}
function renderCart(){
  const codes=Object.keys(cart);
  qs('#cartCnt').textContent=count();
  qs('#lines').innerHTML=codes.length?codes.map(c=>{const p=P[c]; if(!p) return '';const l=qLine(c);
    return `<div class="line"><img src="${esc(p.image)}" alt="" width="64" height="64"><div><h3>${esc(p.name)}</h3><span class="code">${esc(c)}</span><span class="lp num">${l?`${cart[c]} × ${fmt(l.unit)} = ${fmt(l.total)}`:'Calculando…'}</span><div class="r"><span class="step"><button data-dec="${esc(c)}" aria-label="Quitar uno">−</button><span class="num">${cart[c]}</span><button data-inc="${esc(c)}" aria-label="Agregar uno">+</button></span><button class="rm" data-rm="${esc(c)}">Quitar</button></div></div></div>`}).join('')
    :'<p class="empty">Tu pedido está vacío. Agregá productos del catálogo.</p>';
  if(!codes.length){qs('#df').innerHTML=`<div class="msg">Escribinos al WhatsApp <span class="num">6103-3136</span> si querés algo que no está en el catálogo.</div>`;return;}
  if(quoteErr){qs('#df').innerHTML='<div class="warn">No pudimos calcular el precio ahora. Revisá tu conexión e intentá de nuevo.</div>';return;}
  if(!quote){qs('#df').innerHTML='<div class="hint">Calculando precio…</div>';return;}
  const sub=quote.subtotal, falta=quote.missing_for_free_shipping, pct=Math.min(100,sub/FREE()*100), hint=nextTierHint();
  qs('#df').innerHTML=`
    <div class="sum"><span>Subtotal</span><b class="num">${fmt(sub)}</b></div>
    ${hint?`<div class="hint">${esc(hint)}</div>`:''}
    ${quote.made_to_order?`<div class="warn"><b>Litofanía a pedido:</b> es personalizada y tarda mínimo ${quote.lead_days} días. Después de enviar el pedido, mandanos tu foto por WhatsApp.</div>`:''}
    <div class="bar" aria-hidden="true"><i style="width:${pct}%"></i></div>
    <div class="hint ${quote.free_shipping?'ok':''}">${quote.free_shipping?'¡Tu envío es gratis!':'Te faltan '+fmt(falta)+' para envío gratis.'}</div>
    <div class="sum t"><span>Total</span><span class="num">${fmt(sub)}</span></div>
    <label for="who" class="hint">Tu nombre (opcional)</label><input id="who" value="${esc(who)}" autocomplete="name">
    <a class="wa" id="wa" target="_blank" rel="noopener" href="https://wa.me/${WA()}?text=${encodeURIComponent(message())}">Pedir por WhatsApp</a>
    <button class="ghost" id="copy" type="button">Copiar pedido</button>
    <div class="msg" id="msg">Te respondemos para confirmar el pedido. No se cobra nada en esta página.</div>`;
}
function cartOpen(o){ qs('#drawer').classList.toggle('open',o); qs('#scrim').classList.toggle('open',o); qs('#drawer').setAttribute('aria-hidden',!o); if(o) qs('#closeCart').focus(); }

/* ---------- eventos ---------- */
document.addEventListener('click',e=>{
  const b=e.target.closest('button,a'); if(!b) return;
  if(b.dataset.inc){setQty(b.dataset.inc,(cart[b.dataset.inc]||0)+1); if(qs('#dlg').open&&qs('#dlg').dataset.code===b.dataset.inc) openDetail(b.dataset.inc);}
  else if(b.dataset.dec){setQty(b.dataset.dec,(cart[b.dataset.dec]||0)-1); if(qs('#dlg').open&&qs('#dlg').dataset.code===b.dataset.dec) openDetail(b.dataset.dec);}
  else if(b.dataset.rm) setQty(b.dataset.rm,0);
  else if(b.dataset.open) openDetail(b.dataset.open);
  else if(b.dataset.zoom) openZoom(b.dataset.zoom);
  else if(b.dataset.go){ if(qs('#dlg').open) qs('#dlg').close(); location.hash=b.dataset.go;}
  else if(b.dataset.f){filter=filter===b.dataset.f?'todos':b.dataset.f;renderChips();loadPage(true);}
  else if('close' in b.dataset){ qs('#dlg').close(); if('cart' in b.dataset) cartOpen(true); }
  else if(b.id==='openCart') cartOpen(true);
  else if(b.id==='closeCart') cartOpen(false);
  else if(b.id==='retry') init();
  else if(b.id==='copy'){
    const m=message(); const ok2=ok=>{qs('#msg').textContent=ok?'Pedido copiado. Pegalo en WhatsApp al 6103-3136.':'No se pudo copiar. Usá el botón verde de WhatsApp.';};
    try{navigator.clipboard.writeText(m).then(()=>ok2(true),()=>ok2(false));}catch(err){ok2(false);}
  }
});
qs('#scrim').addEventListener('click',()=>cartOpen(false));
qs('#dlg').addEventListener('click',e=>{if(e.target===qs('#dlg')) qs('#dlg').close();});
document.addEventListener('keydown',e=>{if(e.key==='Escape') cartOpen(false);});
qs('#q').addEventListener('input',reload);
qs('#sort').addEventListener('change',()=>loadPage(true));
document.addEventListener('input',e=>{ if(e.target.id==='who'){ who=e.target.value; try{localStorage.setItem('vx-name',who)}catch(err){} const a=qs('#wa'); if(a) a.href=`https://wa.me/${WA()}?text=${encodeURIComponent(message())}`; }});
window.addEventListener('hashchange',route);
if('IntersectionObserver' in window) new IntersectionObserver(es=>{if(es[0].isIntersecting&&cat&&!cat.made_to_order) loadPage(false);},{rootMargin:'600px'}).observe(qs('#more'));

/* ---------- arranque ---------- */
async function init(){
  qs('#cats').innerHTML='<p class="empty">Cargando catálogo…</p>';
  try{
    const [s,c]=await Promise.all([api('/settings'),api('/categories')]);
    for(const k in s){ const v=s[k]; SET[k]=v; }
    PAGE=Number(SET.page_size)||24; CATS=c.items;
    qs('#ship').innerHTML=`<b>Envío gratis</b><span>en compras desde ${fmt(FREE())}</span>`;
    // recuperar los modelos del carrito guardado (descarta los que ya no existen)
    await Promise.all(Object.keys(cart).map(async code=>{try{remember([await api('/products/'+encodeURIComponent(code))]);}catch(e){if(e.status===404) delete cart[code];}}));
    save(); renderChips(); renderCart(); requestQuote();
    await Promise.all([buildCats(),buildMarquee()]); route();
  }catch(e){
    qs('#cats').innerHTML='<p class="empty">No pudimos cargar el catálogo. <button class="ghost" id="retry" type="button">Reintentar</button></p>';
  }
}
init();
})();
