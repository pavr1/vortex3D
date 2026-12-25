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
const hue=s=>{let h=0;for(const c of String(s))h=(h*31+c.charCodeAt(0))%360;return h;};
const ICON={'Llavero':'🔑','Lámpara':'💡','Figura':'🧸','Maceta':'🪴','Soporte':'📱'};
/* Foto reducida: los modelos del Syncer pasan por /media (240, 480 u 800 px); el resto son archivos locales. */
const imgSrc=(p,w)=>!p.image?'':(p.image.startsWith('/media/')?p.image+'?w='+(w||480):p.image);
function ph0(p){const t=p.product_type||'';const mark=ICON[t]||String(p.name||'?').replace(/^(Llavero|Figura|Lámpara)\s+(de\s+)?/i,'').trim().charAt(0).toUpperCase()||'?';
  return `<div class="ph0" style="--h:${hue(p.code)}"><div><b>${esc(mark)}</b><i>${esc(t||'Modelo')}</i></div></div>`;}
function pic(p,w,attrs){return p.image?`<img src="${esc(imgSrc(p,w))}" alt="${esc(p.name)}" ${attrs||'loading="lazy" width="600" height="600"'} data-ph="${esc(p.code)}">`:ph0(p);}
const jstr=v=>typeof v==='string'?v:JSON.stringify(v);

let SET={whatsapp:'50688443317',free_shipping_min:10000,shipping_fee:4000,brand:'Vortex 3D'};

/* ---------- customer-facing texts (edit here only) ---------- */
const PAY={
  sinpe:'SINPE Móvil al 8844-3317, a nombre de Pablo Villalobos.',
  /* free = free-shipping threshold, already formatted (e.g. "₡10,000") */
  policy:free=>[
    'Pagás el 50 % para empezar tu pedido.',
    'El otro 50 % lo pagás cuando te enviemos fotos y video del trabajo terminado, antes del envío por Correos de CR.',
    'Tenés 3 días para pagar el saldo. Si no se paga el saldo antes del envío, el pedido se cancela.',
    'El adelanto no es reembolsable una vez iniciada la impresión.',
    `Los pedidos de llaveros menores a ${free} se pagan al 100 % por adelantado.`
  ],
  steps:[
    ['Elegí tus modelos','Agregalos a Mi pedido.'],
    ['Hacé tu pedido','Completá tus datos en la página y recibís un código de pedido. En las litofanías, tus fotos y el encuadre viajan con el pedido.'],
    ['Pagá por SINPE Móvil','El adelanto (50 %, o 100 % en llaveros chicos). Mandá el comprobante con tu código.'],
    ['Mirá tu pieza terminada','Te mandamos fotos y video antes de enviarla.'],
    ['Pagá el saldo y la enviamos','Tenés 3 días. La enviamos por Correos de CR.']
  ],
  provinces:['San José','Alajuela','Cartago','Heredia','Guanacaste','Puntarenas','Limón']
};
let CATS=[], cat=null;
const P={};                       // caché de modelos por código
let LIST=[], total=0, loading=false, seq=0, done=false, PAGE=24;
let typeSel='', tagSel='', FACETS={types:[],tags:[]};
const ALL={slug:'',name:'Todo el catálogo',tiers:[],media:[],made_to_order:false,lead_days:0,from_price:0};
const FILTERS=[['todos','Todos',''],['art','Articulados','articulado'],['flex','Flexibles','flexible'],['bebe','Bebé','bebé']];
let filter='todos';
let cart={}, who='', quote=null, quoteErr=false, placed=null, sending=false, pending=null, upMsg='', cartNote='';
const F={name:'',phone:'',delivery:'shipping',province:'',canton:'',address:'',notes:''};
try{const s=JSON.parse(localStorage.getItem('vx-cart')||'{}');for(const k in s) if(s[k]>0) cart[k]=Math.min(99,s[k]|0);}catch(e){}
try{who=localStorage.getItem('vx-name')||'';F.name=who}catch(e){}

const remember=ps=>ps.forEach(p=>{P[p.code]=p;});
/* Clave del carrito: 'código' (llaveros, litofanías) o 'código|talla' (modelos por tamaño). */
const kCode=k=>String(k).split('|')[0], kSize=k=>String(k).split('|')[1]||'', kDes=k=>String(k).split('|')[2]||'';
const sized=p=>!!(p&&p.sizes&&p.sizes.length);
const keyOf=(p,size)=>sized(p)?p.code+'|'+(size||p.sizes[0].label):p.code;
const sizeInfo=(p,label)=>sized(p)?(p.sizes.find(z=>z.label===label)||p.sizes[0]):null;
const qtyOf=code=>Object.entries(cart).reduce((a,[k,q])=>a+(kCode(k)===code?q:0),0);
const catOf=p=>CATS.find(c=>c.slug===p.category)||{tiers:[],made_to_order:false,lead_days:0,name:'',from_price:0};
const isMTO=p=>!!p.made_to_order;
const title=p=>isMTO(p)?`${p.title||'Litofanía'} ${p.size_label}`.trim():p.name;
const count=()=>Object.values(cart).reduce((a,b)=>a+b,0);
const save=()=>{try{localStorage.setItem('vx-cart',JSON.stringify(cart))}catch(e){}};
const WA=()=>String(SET.whatsapp).replace(/\D/g,'')||'50688443317';
const FREE=()=>Number(SET.free_shipping_min)||10000;
const FEE=()=>Number(SET.shipping_fee)||4000;
const phoneLabel=()=>{const d=WA().slice(-8);return d.slice(0,4)+'-'+d.slice(4);};
const waLink=text=>`https://wa.me/${WA()}`+(text?`?text=${encodeURIComponent(text)}`:'');
const codeHTML=c=>`<span class="vcode"><b>${esc(c)}</b><button class="copy" type="button" data-copy="${esc(c)}" aria-label="Copiar código ${esc(c)}">Copiar</button></span>`;
function applyContact(){
  document.querySelectorAll('[data-phone]').forEach(e=>e.textContent=phoneLabel());
  document.querySelectorAll('[data-wa]').forEach(e=>e.href=waLink());
  document.querySelectorAll('[data-free]').forEach(e=>e.textContent=fmt(FREE()));
  document.querySelectorAll('[data-fee]').forEach(e=>e.textContent=fmt(FEE()));
  qs('#howSteps').innerHTML=PAY.steps.map(x=>`<li><b>${esc(x[0])}</b><span>${esc(x[1])}</span></li>`).join('');
  qs('#howPolicy').innerHTML=`<h3>Cómo se paga</h3><p style="margin:0">${esc(PAY.sinpe)}</p><ul>${PAY.policy(fmt(FREE())).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>`;
}

/* ---------- diseños de litofanía guardados en el navegador (IndexedDB): fotos, zoom y posición sobreviven a recargar ---------- */
const DES={};   // id -> {thumb,label} para mostrar la línea del carrito
const idb=(()=>{
  let p=null;
  const open=()=>p||(p=new Promise((res,rej)=>{
    if(!window.indexedDB) return rej(new Error('sin IndexedDB'));
    const r=indexedDB.open('vx-designs',1);
    r.onupgradeneeded=()=>r.result.createObjectStore('designs',{keyPath:'id'});
    r.onsuccess=()=>res(r.result); r.onerror=()=>rej(r.error);
  }));
  const tx=(mode,fn)=>open().then(db=>new Promise((res,rej)=>{
    const t=db.transaction('designs',mode), rq=fn(t.objectStore('designs'));
    t.oncomplete=()=>res(rq&&rq.result); t.onerror=()=>rej(t.error); t.onabort=()=>rej(t.error);
  }));
  return {put:d=>tx('readwrite',s=>s.put(d)),get:id=>tx('readonly',s=>s.get(id)),del:id=>tx('readwrite',s=>s.delete(id)),all:()=>tx('readonly',s=>s.getAll())};
})();
const rid=()=>{try{return Array.from(crypto.getRandomValues(new Uint8Array(10)),b=>b.toString(16).padStart(2,'0')).join('')}catch(e){return Array.from({length:20},()=>Math.floor(Math.random()*16).toString(16)).join('')}};
const dropDesign=id=>{ if(!id) return; delete DES[id]; idb.del(id).catch(()=>{}); };

function setQty(key,q){ if(q>0) placed=null; if(q<=0){ delete cart[key]; dropDesign(kDes(key)); } else cart[key]=Math.min(q,99); save(); refreshCard(kCode(key)); renderCart(); requestQuote(); }

/* ---------- cotización (los precios los calcula el servidor) ---------- */
let qTimer=null,qSeq=0;
function requestQuote(){
  clearTimeout(qTimer);
  const items=Object.entries(cart).map(([k,qty])=>{const size=kSize(k), d=kDes(k);return size?(d?{code:kCode(k),qty,size,design:d}:{code:kCode(k),qty,size}):{code:kCode(k),qty};});
  if(!items.length){quote=null;quoteErr=false;qSeq++;renderCart();return;}
  qTimer=setTimeout(async()=>{
    const my=++qSeq;
    try{const q=await api('/quote',{method:'POST',body:JSON.stringify({items})}); if(my===qSeq){quote=q;quoteErr=false;renderCart();}}
    catch(e){ if(my===qSeq){quote=null;quoteErr=true;renderCart();} }
  },150);
}
const qLine=key=>quote&&quote.lines.find(l=>l.code===kCode(key)&&(l.size||'')===kSize(key)&&(l.design||'')===kDes(key));

/* ---------- vistas ---------- */
function swatches(p){
  if(!p.colors||!p.colors.length) return '';
  return '<div class="sw" title="Colores">'+p.colors.map(c=>`<i style="background:${esc(c)}"></i>`).join('')+`<em>${p.colors.length} ${p.colors.length>1?'colores':'color'}</em></div>`;
}
const hvHTML=p=>p.price>0?`<span class="hv"><b>${esc(p.name)}</b><em>${sized(p)?'desde ':''}${fmt(p.price)}</em></span>`:`<span class="hv"><b>${esc(p.name)}</b></span>`;
function cardHTML(p,i){
  const q=qtyOf(p.code), c=catOf(p), st=`style="--i:${(i||0)%12}"`;
  const priced=p.price>0, sz=sized(p), k0=keyOf(p);
  const act=!priced?`<a class="quote-btn" target="_blank" rel="noopener" href="https://wa.me/${WA()}?text=${encodeURIComponent('Hola, quiero cotizar el modelo '+p.name+' ('+p.code+')')}">Cotizar</a>`
    :sz?`${q?`<span class="inord">${q} en pedido</span>`:''}<button class="add" data-pick="${esc(p.code)}">Agregar</button>`
    :q?`<span class="step"><button data-dec="${esc(p.code)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(p.code)}" aria-label="Agregar uno">+</button></span>`
      :`<button class="add" data-inc="${esc(p.code)}">Agregar</button>`;
  if(isMTO(p)) return `<article class="card lito" ${st}><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p)}${hvHTML(p)}<span class="tag">Contra pedido</span>${p.illustrative?'<span class="tag2">Imagen ilustrativa</span>':''}</button>
  <div class="body"><h3>${esc(title(p))}</h3>${codeHTML(p.code)}<span class="code">Contra pedido</span>
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b><small>con tu foto</small></div>${act}</div></div></article>`;
  const from=c.from_price&&c.from_price<p.price?`<small>desde ${fmt(c.from_price)} c/u</small>`:'';
  const pr=sz?`<small>desde</small><b class="num">${fmt(p.price)}</b><small>según tamaño</small>`:priced?`<b class="num">${fmt(p.price)}</b>${from}`:`<b style="font-size:15px">A cotizar</b>`;
  return `<article class="card" ${st}><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p)}${hvHTML(p)}${p.product_type?`<span class="ttag">${esc(p.product_type)}</span>`:''}</button>
  <div class="body"><h3>${esc(p.name)}</h3>${codeHTML(p.code)}${swatches(p)}
  <div class="row"><div class="price">${pr}</div>${act}</div></div></article>`;
}
const skeletons=n=>Array.from({length:n},()=>'<article class="card sk" aria-hidden="true"><div class="ph"></div><div class="body"><div class="ln" style="width:70%"></div><div class="ln" style="width:35%;height:10px"></div><div class="ln" style="width:50%;margin-top:auto"></div></div></article>').join('');
let drawn=0;
function renderCards(){
  const el=qs('#cards');
  if(drawn>LIST.length) drawn=0;
  if(!drawn) el.innerHTML='';
  el.querySelectorAll('.sk').forEach(s=>s.remove());
  if(LIST.length>drawn){ el.insertAdjacentHTML('beforeend',LIST.slice(drawn).map((p,i)=>cardHTML(p,i)).join('')); drawn=LIST.length; }
  if(loading) el.insertAdjacentHTML('beforeend',skeletons(LIST.length?4:8));
  qs('#empty').hidden=LIST.length>0||loading;
  qs('#spin').hidden=!(loading&&LIST.length);
  const em=qs('#endmsg'); em.hidden=!(done&&LIST.length>PAGE); em.textContent=`Viste los ${total} modelos${cat&&cat.slug?' de '+cat.name:''}. ¿No ves lo que buscás? Escribinos por WhatsApp, tenemos miles más.`;
  if(cat&&!cat.made_to_order) qs('#count').textContent=loading&&!LIST.length?'Cargando…':`${total} ${total===1?'modelo':'modelos'}`+(LIST.length<total?` · mostrando ${LIST.length}`:'');
}
/* Re-dibujar una tarjeta (cambió su cantidad) sin tocar las demás. */
function refreshCard(code){
  const i=LIST.findIndex(p=>p.code===code); if(i<0) return;
  const old=qs('#cards').children[i]; if(!old) return;
  const t=document.createElement('div'); t.innerHTML=cardHTML(LIST[i],i); const n=t.firstElementChild; n.style.animation='none'; old.replaceWith(n);
}
const facetCount=n=>n>999?(Math.round(n/100)/10)+'k':n;
function renderChips(){
  const tr=qs('#typeRow'), gr=qs('#tagRow');
  const types=FACETS.types, onlyLl=cat&&cat.slug==='llaveros';
  tr.hidden=!(types.length>1||onlyLl);
  tr.innerHTML=(tr.hidden?'':'<span class="lbl">Tipo</span>'+
    `<button class="chip" type="button" data-t="" aria-pressed="${!typeSel&&filter==='todos'}">Todos</button>`+
    types.map(t=>`<button class="chip" type="button" data-t="${esc(t.name)}" aria-pressed="${typeSel===t.name}">${esc(t.name)}<small>${facetCount(t.count)}</small></button>`).join('')+
    (onlyLl?FILTERS.slice(1).map(f=>`<button class="chip" type="button" data-f="${f[0]}" aria-pressed="${f[0]===filter}">${f[1]}</button>`).join(''):''));
  const tags=FACETS.tags;
  gr.hidden=!tags.length;
  gr.innerHTML=gr.hidden?'':'<span class="lbl">Temas</span>'+tags.map(t=>`<button class="chip tg" type="button" data-tag="${esc(t.name)}" aria-pressed="${tagSel===t.name}">${esc(t.name)}<small>${facetCount(t.count)}</small></button>`).join('');
}
const searchText=()=>{const t=qs('#q').value.trim();const f=FILTERS.find(x=>x[0]===filter)[2];return [t,f].filter(Boolean).join(' ');};

async function loadPage(reset){
  if(!cat) return;
  if(reset){seq++;LIST=[];total=0;done=false;drawn=0;loadPage.retries=0;}
  if(loading&&!reset||done) return;
  const my=seq; loading=true; renderCards();
  if(reset) loadFacets();
  const sort=qs('#sort').value==='za'?'name_desc':'name';
  const q=new URLSearchParams({limit:cat.made_to_order?100:PAGE,offset:LIST.length,sort});
  if(cat.slug) q.set('category',cat.slug);
  if(typeSel) q.set('type',typeSel);
  if(tagSel) q.set('tag',tagSel);
  const t=searchText(); if(t) q.set('q',t);
  let retrying=false;
  try{
    const r=await api('/products?'+q);
    if(my!==seq) return;
    remember(r.items); LIST=LIST.concat(r.items); total=r.total; done=LIST.length>=total||!r.items.length;
    qs('#err').hidden=true; loadPage.retries=0;
  }catch(e){
    if(my===seq){
      // fallo momentáneo (p. ej. el servidor se está reiniciando): reintenta solo hasta 3 veces antes de mostrar el error
      if((loadPage.retries=(loadPage.retries||0)+1)<=3){ retrying=true; setTimeout(()=>{ if(my===seq) loadPage(false); },1200*loadPage.retries); }
      else { qs('#err').hidden=false; done=true; loadPage.retries=0; }
    }
  }
  finally{ if(my===seq){loading=false;renderCards(); if(!retrying) setTimeout(()=>{const m=qs('#more'); if(!done&&cat&&!cat.made_to_order&&m.getBoundingClientRect().top<innerHeight+600) loadPage(false);},60);} }
}
// Conteos de Tipo y Temas según la búsqueda y los filtros activos (misma lógica que /products).
let facetSeq=0;
function loadFacets(){
  if(!cat||cat.made_to_order) return;
  const my=++facetSeq, c=cat, q=new URLSearchParams();
  if(c.slug) q.set('category',c.slug);
  if(typeSel) q.set('type',typeSel);
  if(tagSel) q.set('tag',tagSel);
  const t=searchText(); if(t) q.set('q',t);
  api('/facets?'+q).then(f=>{
    if(my!==facetSeq||cat!==c) return;
    if(tagSel&&!f.tags.some(x=>x.name===tagSel)) f.tags.unshift({name:tagSel,count:0});
    FACETS=f; renderChips();
  }).catch(()=>{});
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
  setTimeout(()=>{try{lzBarSize()}catch(e){}},80);
  const h=decodeURIComponent(location.hash.replace('#','')); let c=null, term='';
  if(h.startsWith('buscar')){ c=ALL; term=h.slice(7); }
  else c=CATS.find(x=>x.slug===h)||null;
  cat=c; LIST=[]; seq++; drawn=0; typeSel=''; tagSel=''; filter='todos'; FACETS={types:[],tags:[]};
  qs('#viewHome').hidden=!!c; qs('#viewCat').hidden=!c;
  if(c){
    qs('#catTitle').textContent=c===ALL?(term?`Resultados para “${term}”`:'Todo el catálogo'):c.name; qs('#q').value=term;
    const mto=c.made_to_order;
    qs('#llTop').hidden=mto||!c.tiers.length; qs('#llTools').hidden=mto; qs('#litoTop').hidden=!mto; qs('#litoSteps').hidden=!mto; qs('#cards').hidden=mto;
    qs('#tiers').innerHTML=tiersHTML(c);
    if(mto){
      qs('#litoNote').innerHTML=`<b class="t">Hecha contra pedido</b><span>Personalizada con tu foto</span>`;
      buildGallery(c); renderLito();
    } else {
      /* los chips se cargan en loadPage(true) con loadFacets() */
    }
    renderChips(); renderCards(); loadPage(true);
    if(c===ALL&&document.activeElement===qs('#hq')) setTimeout(()=>{const q=qs('#q'); q.focus(); q.setSelectionRange(q.value.length,q.value.length);},0);
  }
  window.scrollTo(0,0);
}
function buildGallery(c){
  qs('#gal').innerHTML=c.media.map((m,i)=>`<button type="button" data-zoom="${esc(m.path)}" aria-label="Ampliar ejemplo ${i+1}"><img src="${esc(m.path)}" alt="${esc(m.caption)} ${i+1}" loading="lazy"></button>`).join('');
}
async function buildCats(){
  const mos=await Promise.all(CATS.map(async c=>{
    if(c.media.length) return shuffle(c.media.map(m=>({img:m.path}))).slice(0,4);
    try{const r=await api('/products?'+new URLSearchParams({category:c.slug,sort:'random',limit:4,image:1}));remember(r.items);return r.items.map(p=>({img:imgSrc(p,240)}));}catch(e){return [];}
  }));
  qs('#cats').innerHTML=CATS.map((c,i)=>{
    const line=c.made_to_order?`Con tu foto · desde <span class="num">${fmt(c.from_price)}</span> · contra pedido`:`${c.count.toLocaleString('en-US')} modelos${c.from_price?` · desde <span class="num">${fmt(c.from_price)}</span>`:''}`;
    const cells=[0,1,2,3].map(k=>mos[i][k]?`<img src="${esc(mos[i][k].img)}" alt="" loading="lazy" data-ph="m">`:`<div class="ph0" style="--h:${hue(c.slug+k)}"><div><b>${esc(c.name.charAt(0))}</b></div></div>`).join('');
    return `<a class="cat" href="#${esc(c.slug)}"><div class="mosaic">${cells}</div><div class="cb"><div><h2>${esc(c.name)}</h2><p>${line}</p></div><span class="go">Ver</span></div></a>`;
  }).join('');
}
let modelsShown=0, modelsAnim=0, modelsTimer=0;
function modelsTotal(cats){return cats.filter(c=>!c.made_to_order).reduce((s,c)=>s+(Number(c.count)||0),0);}
function showModelsHero(){
  const n=modelsTotal(CATS), box=qs('#modelsHero'), el=qs('#modelsN');
  if(!box||!el||!n){if(box) box.hidden=true; return;}
  box.hidden=false;
  const from=modelsShown;
  if(n===from){el.textContent=n.toLocaleString('en-US'); return;}
  const put=v=>{el.textContent=Math.round(v).toLocaleString('en-US');};
  const id=++modelsAnim; modelsShown=n;
  if(window.matchMedia('(prefers-reduced-motion:reduce)').matches){put(n);return;}
  const t0=performance.now(), dur=1400;
  (function f(t){if(id!==modelsAnim) return; const k=Math.min(1,(t-t0)/dur); put(from+(n-from)*(1-Math.pow(1-k,3))); if(k<1) requestAnimationFrame(f);})(t0);
}
async function refreshModels(){
  try{
    const c=await api('/categories',{cache:'no-store'});
    if(c&&Array.isArray(c.items)){ CATS=c.items; showModelsHero(); }
  }catch(e){/* deja el valor anterior */}
}
function startModelsRefresh(){
  const home=()=>!location.hash.replace('#','');
  clearInterval(modelsTimer);
  modelsTimer=setInterval(()=>{if(!document.hidden) refreshModels();},30000);
  document.addEventListener('visibilitychange',()=>{if(!document.hidden) refreshModels();});
  window.addEventListener('focus',refreshModels);
  window.addEventListener('hashchange',()=>{if(home()) refreshModels();});
}
async function buildMarquee(){
  let items=[];
  try{
    const mto=CATS.filter(c=>c.made_to_order);
    const r=await api('/products?'+new URLSearchParams({sort:'random',limit:18,image:1}));
    remember(r.items);
    items=r.items.map(p=>({img:imgSrc(p,240),label:p.name.replace(/^Llavero (de )?/,''),a:`data-open="${esc(p.code)}"`,n:p.name}));
    mto.forEach(c=>shuffle(c.media).slice(0,3).forEach(m=>items.push({img:m.path,label:'Litofanía con tu foto',a:`data-go="${esc(c.slug)}"`,n:c.name})));
    items=shuffle(items);
  }catch(e){return;}
  if(!items.length) return;
  const grp=h=>'<div class="grp"'+(h?' aria-hidden="true"':'')+'>'+items.map(p=>`<button class="mi" type="button" ${p.a}${h?' tabindex="-1"':''} aria-label="Ver ${esc(p.n)}"><img src="${esc(p.img)}" alt="" width="128" height="128" data-ph="m"><span>${esc(p.label)}</span></button>`).join('')+'</div>';
  qs('#track').innerHTML=grp(false)+grp(true);
}

/* ---------- detalle ---------- */
function openDetail(code){
  const p=P[code]; if(!p) return;
  const sz=sized(p), size=sz?(openDetail.size&&openDetail.code===code?openDetail.size:p.sizes[0].label):'', key=keyOf(p,size), q=cart[key]||0, c=catOf(p), d=qs('#dlg');
  openDetail.code=code; openDetail.size=size; const zi=sizeInfo(p,size);
  const tierTxt=c.tiers.length>1?c.tiers.map(t=>t.min_qty===1?`1 · ${fmt(t.unit_price)}`:`${fmt(t.unit_price)} c/u desde ${t.min_qty}`).join(' · '):'';
  d.innerHTML=`<div style="position:relative"><button class="close" data-close type="button" aria-label="Cerrar">✕</button><div class="det"><div class="pic">${pic(p,800,'')}</div>
  <div class="info">${codeHTML(p.code)}<h2>${esc(title(p))}</h2>${p.product_type?`<div class="tagrow"><span>${esc(p.product_type)}</span>${p.tags.map(t=>`<span>${esc(t)}</span>`).join('')}</div>`:''}${swatches(p)}
  ${isMTO(p)?`<ul class="facts">${(p.facts.length?p.facts:[p.description,'Hecha contra pedido']).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>${p.illustrative?'<p class="hint">Imagen ilustrativa: el resultado depende de tu foto.</p>':''}
  <div class="price"><b class="num">${fmt(p.price)}</b><small>Armala con tus fotos en el formulario de litofanías</small></div>`
  :`<ul class="facts"><li>${esc(p.product_type?'Impreso en 3D · '+p.product_type:p.description)}</li><li>Acabado limpio, sin pintar a mano</li></ul>
  ${sz?`<div class="sizes" role="group" aria-label="Tamaño">${p.sizes.map(z=>`<button type="button" class="szb" data-size="${esc(z.label)}" aria-pressed="${z.label===size}"><b>${esc(z.label)}</b><span>${z.cm} cm</span><em class="num">${fmt(z.price)}</em></button>`).join('')}</div>
  <div class="price"><b class="num">${fmt(zi.price)}</b><small>Tamaño ${esc(zi.label)} · ${zi.cm} cm</small></div>`:`<div class="price">${p.price>0?`<b class="num">${fmt(p.price)}</b><small>${esc(tierTxt)}</small>`:'<b>Consultá el precio</b><small>Te cotizamos por WhatsApp</small>'}</div>`}`}
  <div class="row">${p.price<=0?`<a class="quote-btn" target="_blank" rel="noopener" href="https://wa.me/${WA()}?text=${encodeURIComponent('Hola, quiero cotizar el modelo '+p.name+' ('+p.code+')')}">Cotizar por WhatsApp</a>`:q?`<span class="step"><button data-dec="${esc(key)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(key)}" aria-label="Agregar uno">+</button></span>`:`<button class="add" data-inc="${esc(key)}">Agregar a mi pedido</button>`}<button class="ghost" data-close data-cart type="button">Ver mi pedido</button></div>
  <div id="sim"></div></div></div></div>`;
  d.dataset.code=code; if(!d.open) d.showModal();
  api('/products/'+encodeURIComponent(code)+'/similar?limit=4').then(r=>{
    if(d.dataset.code!==code||!r.items.length) return; remember(r.items);
    const el=qs('#sim'); if(el) el.innerHTML='<p class="hint" style="margin:14px 0 6px">También te pueden gustar</p><div style="display:flex;gap:8px">'+r.items.map(s=>`<button type="button" data-open="${esc(s.code)}" aria-label="Ver ${esc(s.name)}" style="all:unset;cursor:pointer;flex:1;min-width:0">${s.image?`<img src="${esc(imgSrc(s,240))}" alt="${esc(s.name)}" loading="lazy" data-ph="m" style="width:100%;aspect-ratio:1;object-fit:cover;border-radius:12px">`:ph0(s)}</button>`).join('')+'</div>';
  }).catch(()=>{});
}
function openZoom(path){
  const d=qs('#dlg'); d.dataset.code='';
  d.innerHTML=`<div style="position:relative"><button class="close" data-close type="button" aria-label="Cerrar">✕</button><img src="${esc(path)}" alt="Ejemplo de litofanía encendida" style="width:100%;max-height:86vh;object-fit:contain;background:#130e2a;border-radius:18px"></div>`;
  if(!d.open) d.showModal();
}

/* ---------- popup: elegir tamaño antes de guardar al pedido ---------- */
const PK={code:'',size:'',qty:1};
function renderPick(){
  const p=P[PK.code], d=qs('#pick'); if(!p||!sized(p)) return;
  const zi=sizeInfo(p,PK.size), tot=zi.price*PK.qty, ya=cart[keyOf(p,zi.label)]||0;
  d.innerHTML=`<div style="position:relative;padding:20px 20px 22px"><button class="close" data-pclose type="button" aria-label="Cerrar">✕</button>
  <div class="pk-head"><div class="pk-pic">${pic(p,240,'')}</div><div><span class="code">${esc(p.code)}</span><h2 style="font-size:22px;line-height:1.15;margin:2px 0 0">${esc(p.name)}</h2></div></div>
  <p class="hint" style="margin:14px 0 8px"><b>Elegí el tamaño</b> (alto aproximado y precio)</p>
  <div class="sizes" role="group" aria-label="Tamaño">${p.sizes.map(z=>`<button type="button" class="szb" data-psize="${esc(z.label)}" aria-pressed="${z.label===zi.label}"><b>${esc(z.label)}</b><span>${z.cm} cm</span><em class="num">${fmt(z.price)}</em></button>`).join('')}</div>
  <div class="price" style="margin:14px 0 4px"><b class="num">${fmt(zi.price)}</b><small>Tamaño ${esc(zi.label)} · ${zi.cm} cm${ya?` · ya tenés ${ya} en tu pedido`:''}</small></div>
  <div class="row" style="align-items:center;gap:12px;margin-top:10px"><span class="step"><button data-pqty="-1" aria-label="Quitar uno" type="button">−</button><span class="num">${PK.qty}</span><button data-pqty="1" aria-label="Agregar uno" type="button">+</button></span>
  <button class="add" data-psave type="button" style="flex:1;padding:12px 14px">Guardar en mi pedido · ${fmt(tot)}</button></div>
  <p class="hint" style="margin:10px 0 0">Envío ${fmt(FEE())}. Gratis después de ${fmt(FREE())} de compra.</p></div>`;

  d.querySelectorAll('.pk-pic img').forEach(i=>{i.loading='eager'});
}
function openPick(code){
  const p=P[code]; if(!p||!sized(p)) return;
  PK.code=code; PK.size=p.sizes[0].label; PK.qty=1; renderPick();
  const d=qs('#pick'); if(!d.open) d.showModal();
}

/* ---------- carrito y pedido directo ---------- */
function nextTierHint(){
  const per={}; Object.entries(cart).forEach(([c,q])=>{const p=P[kCode(c)]; if(p&&!sized(p)) per[p.category]=(per[p.category]||0)+q;});
  for(const slug in per){const c=CATS.find(x=>x.slug===slug); if(!c||c.tiers.length<2) continue;
    const nx=c.tiers.find(t=>t.min_qty>per[slug]); if(nx) return `${c.name}: con ${nx.min_qty-per[slug]} más, cada uno baja a ${fmt(nx.unit_price)}.`;}
  return '';
}
function formHTML(){
  const ship=F.delivery==='shipping';
  const prov=PAY.provinces.map(p=>`<option${F.province===p?' selected':''}>${esc(p)}</option>`).join('');
  return `<h3 style="font-size:18px">Tus datos</h3>
    <label class="lb" for="f-name">Nombre completo</label><input type="text" id="f-name" value="${esc(F.name)}" maxlength="80" autocomplete="name" required>
    <label class="lb" for="f-phone">Teléfono (8 dígitos)</label><input type="tel" id="f-phone" value="${esc(F.phone)}" maxlength="16" inputmode="tel" autocomplete="tel" placeholder="8888-8888" required>
    <fieldset style="border:0;padding:0;margin:0"><legend class="lb">¿Cómo lo recibís?</legend>
      <label class="opt"><input type="radio" name="f-delivery" value="shipping"${ship?' checked':''}> Envío por Correos de CR</label>
      <label class="opt"><input type="radio" name="f-delivery" value="pickup"${ship?'':' checked'}> Lo recojo</label></fieldset>
    ${ship?`<label class="lb" for="f-province">Provincia</label><select id="f-province"><option value="">Elegí…</option>${prov}</select>
    <label class="lb" for="f-canton">Cantón</label><input type="text" id="f-canton" value="${esc(F.canton)}" maxlength="40" autocomplete="address-level2">
    <label class="lb" for="f-address">Dirección con señas</label><textarea id="f-address" maxlength="200" autocomplete="street-address">${esc(F.address)}</textarea>`:''}
    <label class="lb" for="f-notes">Notas (opcional)</label><textarea id="f-notes" maxlength="500" placeholder="Colores, fechas, dudas…">${esc(F.notes)}</textarea>
    <div class="hp" aria-hidden="true"><label for="f-website">No llenar este campo</label><input type="text" id="f-website" tabindex="-1" autocomplete="off"></div>`;
}
function renderCart(){
  const codes=Object.keys(cart);
  qs('#cartCnt').textContent=count();
  qs('#drawerTitle').textContent=placed?'¡Pedido recibido!':'Mi pedido';
  if(placed){ qs('#lines').innerHTML=''; qs('#df').innerHTML=confirmHTML(placed); return; }
  if(pending){ qs('#df').innerHTML=`<div class="warn" role="alert"><b>Tu pedido ${esc(pending.code)} quedó registrado, pero todavía no está completo.</b> ${esc(upMsg)} Anotá tu código por si acaso.</div><button class="wa" id="retryUp" type="button">Reintentar subida de fotos</button>`; return; }
  if(sending&&upMsg){ qs('#df').innerHTML=`<div class="hint" role="status">${esc(upMsg)} No cierres esta página.</div>`; return; }
  qs('#lines').innerHTML=(cartNote?`<div class="warn" role="alert">${esc(cartNote)}</div>`:'')+(codes.length?codes.map(c=>{const p=P[kCode(c)]; if(!p) return '';const l=qLine(c);const zi=kSize(c)?sizeInfo(p,kSize(c)):null;
    const dz=kDes(c)&&DES[kDes(c)];
    return `<div class="line">${dz?`<img src="${dz.thumb}" alt="" width="64" height="64">`:p.image?`<img src="${esc(imgSrc(p,240))}" alt="" width="64" height="64" data-ph="m">`:ph0(p)}<div><h3>${esc(l&&kCode(c)===LITHO.code?l.name:p.name)}${zi?` <small>(${esc(zi.label)} ${zi.cm} cm)</small>`:''}</h3>${codeHTML(kCode(c))}${dz?`<span class="lp">${esc(dz.label)}</span>`:''}<span class="lp num">${l?`${cart[c]} × ${fmt(l.unit)}`:'Calculando…'}</span><span class="lp num">${l?`Subtotal: <b>${fmt(l.total)}</b>`:''}</span><div class="r"><span class="step"><button data-dec="${esc(c)}" aria-label="Quitar uno">−</button><span class="num">${cart[c]}</span><button data-inc="${esc(c)}" aria-label="Agregar uno">+</button></span><button class="rm" data-rm="${esc(c)}">Quitar</button></div></div></div>`}).join('')
    :'<p class="empty">Tu pedido está vacío. Agregá productos del catálogo.</p>');
  if(!codes.length){qs('#df').innerHTML=`<div class="msg">¿Querés algo que no está en el catálogo? <a class="wlink" href="${waLink()}" target="_blank" rel="noopener">Escribinos al ${phoneLabel()}</a>.</div>`;return;}
  if(quoteErr){qs('#df').innerHTML='<div class="warn">No pudimos calcular el precio ahora. Revisá tu conexión e intentá de nuevo.</div>';return;}
  if(!quote){qs('#df').innerHTML='<div class="hint">Calculando precio…</div>';return;}
  const sub=quote.subtotal, falta=quote.missing_for_free_shipping, pct=Math.min(100,sub/FREE()*100), hint=nextTierHint();
  qs('#df').innerHTML=`
    <div class="sum"><span>Subtotal</span><b class="num">${fmt(sub)}</b></div>
    ${hint?`<div class="hint">${esc(hint)}</div>`:''}
    ${quote.made_to_order?`<div class="warn"><b>Litofanía contra pedido:</b> es personalizada. Tus fotos y el encuadre de cada litofanía se envían junto con tu pedido.</div>`:''}
    <div class="bar" aria-hidden="true"><i style="width:${pct}%"></i></div>
    <div class="sum"><span>Envío</span><b class="num">${quote.free_shipping?'Gratis':fmt(quote.shipping_fee)}</b></div>
    <div class="hint ${quote.free_shipping?'ok':''}">${quote.free_shipping?'¡Tu envío es gratis!':'Te faltan '+fmt(falta)+' para envío gratis.'}</div>
    <div class="sum t"><span>Total</span><span class="num">${fmt(quote.total)}</span></div>
    <form id="orderForm" class="df" style="padding:0;border:0" novalidate>${formHTML()}
      <div class="err" id="ferr" role="alert" hidden></div>
      <button class="wa" id="send" type="submit"${sending?' disabled':''}>${sending?'Enviando…':'Hacer mi pedido'}</button>
      <div class="msg">Todavía no se cobra nada. Al hacer el pedido te damos tu código y los datos de pago. ¿Dudas? <a class="wlink" href="${waLink()}" target="_blank" rel="noopener">Escribinos al ${phoneLabel()}</a>.</div>
    </form>`;
}
function confirmHTML(o){
  const lines=o.lines.map(l=>`<div class="sum"><span>${l.qty} × ${esc(l.name)}<br><span class="code">${esc(l.code)}</span></span><b class="num">${fmt(l.total)}</b></div>`).join('');
  const pay=o.payment_mode==='full'
    ?`<p style="margin:0">Pagá <b class="num">${fmt(o.pay_now)}</b> (100 % por adelantado) para que empecemos.</p>`
    :`<p style="margin:0">Pagá ahora <b class="num">${fmt(o.pay_now)}</b> (50 %) para que empecemos. El saldo de <b class="num">${fmt(o.pay_later)}</b> lo pagás cuando te enviemos fotos y video del trabajo terminado.</p>`;
  return `<div class="done" style="display:flex;flex-direction:column;gap:12px">
    <div class="box"><span class="hint">Tu código de pedido</span><div class="big">${esc(o.code)}</div><button class="copy" type="button" data-copy="${esc(o.code)}">Copiar código</button></div>
    <div>${lines}<div class="sum t"><span>Subtotal</span><span class="num">${fmt(o.total)}</span></div><p class="hint" style="margin:4px 0 0">${esc(o.shipping_note)}</p></div>
    <div class="box"><h3>Cómo pagar</h3>${pay}<p style="margin:8px 0 0"><b>${esc(PAY.sinpe)}</b></p><p class="hint" style="margin:6px 0 0">Mandá el comprobante con tu código ${esc(o.code)} al ${phoneLabel()}.</p></div>
    ${o.made_to_order?`<div class="warn"><b>Litofanía:</b> tus fotos y el encuadre ya quedaron guardados con el pedido.</div>`:''}
    <div class="policy" style="margin:0"><h3>Condiciones de pago</h3><ul>${PAY.policy(fmt(FREE())).map(x=>`<li>${esc(x)}</li>`).join('')}</ul></div>
    <a class="wlink" href="${waLink(`Hola, hice el pedido ${o.code} y quiero enviar el comprobante.`)}" target="_blank" rel="noopener">Consultas o comprobante por WhatsApp (${phoneLabel()})</a>
    <button class="ghost" id="newOrder" type="button">Hacer otro pedido</button></div>`;
}
async function submitOrder(){
  if(sending) return;
  const err=m=>{const e=qs('#ferr'); e.textContent=m; e.hidden=false; e.scrollIntoView({block:'nearest'});};
  const body={name:F.name,phone:F.phone,delivery:F.delivery,province:F.province,canton:F.canton,address:F.address,notes:F.notes,
    photo_later:false,website:(qs('#f-website')||{}).value||'',
    items:Object.entries(cart).map(([k,qty])=>kDes(k)?{code:kCode(k),qty,size:kSize(k),design:kDes(k)}:{code:kCode(k),qty,size:kSize(k)})};
  if(F.name.trim().length<2) return err('Escribí tu nombre completo.');
  if(!/^(?:\+?506)?[\s-]*[1-9]\d{3}[\s-]*\d{4}$/.test(F.phone.trim())) return err('Escribí un teléfono de 8 dígitos, por ejemplo 8844-3317.');
  if(F.delivery==='shipping'&&(!F.province||!F.canton.trim()||!F.address.trim())) return err('Para el envío necesitamos provincia, cantón y dirección con señas.');
  // cada litofanía del carrito lleva su diseño; si falta en este navegador no se puede pedir
  for(const k of Object.keys(cart)) if(kCode(k)===LITHO.code&&!DES[kDes(k)]) return err('Una litofanía de tu pedido perdió sus fotos en este navegador. Quitala del pedido y armala de nuevo.');
  sending=true; upMsg=''; renderCart();
  let o;
  try{
    o=await api('/orders',{method:'POST',body:JSON.stringify(body)});
  }catch(e){
    sending=false; renderCart();
    return err(e.status===429?'Recibimos muchos pedidos desde tu conexión. Esperá unos minutos o escribinos al '+phoneLabel()+'.':(e.status===422&&e.detail)?e.detail:'No pudimos enviar tu pedido. Revisá tu conexión e intentá de nuevo.');
  }
  try{localStorage.setItem('vx-name',F.name)}catch(e){}
  await finishOrder(o);
}
/* Sube los diseños de litofanía del pedido ya creado; solo con todo subido se muestra el pedido como hecho. */
async function finishOrder(o){
  const ds=o.lines.filter(l=>l.design);
  try{
    for(let i=0;i<ds.length;i++){ upMsg=`Subiendo las fotos de tu litofanía (${i+1} de ${ds.length})…`; sending=true; pending=null; renderCart(); await uploadDesign(o.code,ds[i].design); }
  }catch(e){
    sending=false; pending=o; upMsg=e&&e.status===429?'Hay muchas subidas desde tu conexión. Esperá unos minutos y reintentá.':'No pudimos subir las fotos de tu litofanía. Revisá tu conexión y reintentá.';
    renderCart(); return;
  }
  ds.forEach(l=>dropDesign(l.design));
  placed=o; pending=null; cart={}; save(); quote=null; sending=false; upMsg='';
  F.notes=''; renderCards(); renderCart(); qs('#drawer').scrollTop=0;
}
/* ---- recorte final de cada cara: exactamente lo que se ve dentro del marco, en alta resolución ---- */
function lzPanelCm(d,i){
  const gg=lzGeo(d.shape,d.size,d.orient);
  if(gg){ return [d.faces===4&&i%2===1?({P:10,M:13,L:15})[d.size]||10:gg.ww/10, gg.wh/10]; }
  const s=LITHO.shapes.find(x=>x.id===d.shape)||LITHO.shapes[0], z=s.sizes.find(x=>x.key===d.size)||s.sizes[0];
  const n=(z.label.match(/\d+/g)||['10']).map(Number), a=n[0], b=n[1]||n[0];
  let w=Math.min(a,b), h=Math.max(a,b);
  if(s.orient&&d.orient==='h'){const t=w;w=h;h=t;}
  if(d.faces===4&&i%2===1) w=({P:10,M:13,L:15})[d.size]||10;
  return [w,h];
}
async function cropBlob(d,i){
  const f=d.fd[i], [pw,ph]=lzPanelCm(d,i), k=1600/Math.max(pw,ph), W=Math.round(pw*k), H=Math.round(ph*k);
  const bmp=await createImageBitmap(f.orig);
  const c=document.createElement('canvas'); c.width=W; c.height=H; const g=c.getContext('2d');
  const zoom=Math.min(4,Math.max(1,f.zoom)), base=Math.max(W/bmp.width,H/bmp.height)*zoom, dw=bmp.width*base, dh=bmp.height*base;
  const mx=Math.max(0,(dw-W)/2), my=Math.max(0,(dh-H)/2), ox=Math.max(-1,Math.min(1,f.ox)), oy=Math.max(-1,Math.min(1,f.oy));
  g.fillStyle='#fff'; g.fillRect(0,0,W,H);
  g.drawImage(bmp,(W-dw)/2+ox*mx,(H-dh)/2+oy*my,dw,dh);
  if(bmp.close) bmp.close();
  return new Promise((res,rej)=>c.toBlob(b=>b?res(b):rej(new Error('recorte')),'image/png'));
}
async function uploadDesign(code,id){
  const d=await idb.get(id); if(!d) throw new Error('diseño perdido');
  await lzLoad();
  const fd=new FormData();
  fd.append('config',JSON.stringify({theme:d.theme||'',faces:d.fd.map(f=>({zoom:f.zoom,ox:f.ox,oy:f.oy}))}));
  for(let i=0;i<d.fd.length;i++){
    fd.append('original'+(i+1),d.fd[i].orig,'original.jpg');
    fd.append('crop'+(i+1),await cropBlob(d,i),'crop.png');
  }
  const r=await fetch(API+'/orders/'+encodeURIComponent(code)+'/designs/'+encodeURIComponent(id),{method:'POST',body:fd});
  if(!r.ok){const e=new Error('subida '+r.status); e.status=r.status; throw e;}
}
function cartOpen(o){ qs('#drawer').classList.toggle('open',o); qs('#scrim').classList.toggle('open',o); qs('#drawer').setAttribute('aria-hidden',!o); if(o) qs('#closeCart').focus(); }

/* ---------- eventos ---------- */
document.addEventListener('click',e=>{
  const b=e.target.closest('button,a'); if(!b) return;
  if(b.dataset.pick) openPick(b.dataset.pick);
  else if(b.dataset.psize){PK.size=b.dataset.psize; renderPick();}
  else if(b.dataset.pqty){PK.qty=Math.max(1,Math.min(99,PK.qty+Number(b.dataset.pqty))); renderPick();}
  else if('pclose' in b.dataset) qs('#pick').close();
  else if('psave' in b.dataset){const p=P[PK.code]; if(p){const k=keyOf(p,PK.size); setQty(k,(cart[k]||0)+PK.qty);} qs('#pick').close(); cartOpen(true);}
  else if(b.dataset.inc&&kCode(b.dataset.inc)===LITHO.code&&!kDes(b.dataset.inc)){ if(qs('#dlg').open) qs('#dlg').close(); location.hash='litofanias'; }   // la litofanía se arma en su formulario (fotos y marco)
  else if(b.dataset.inc){setQty(b.dataset.inc,(cart[b.dataset.inc]||0)+1); if(qs('#dlg').open&&qs('#dlg').dataset.code===kCode(b.dataset.inc)) openDetail(kCode(b.dataset.inc));}
  else if(b.dataset.dec){setQty(b.dataset.dec,(cart[b.dataset.dec]||0)-1); if(qs('#dlg').open&&qs('#dlg').dataset.code===kCode(b.dataset.dec)) openDetail(kCode(b.dataset.dec));}
  else if(b.dataset.rm) setQty(b.dataset.rm,0);
  else if(b.dataset.size){ openDetail.size=b.dataset.size; openDetail(qs('#dlg').dataset.code); }
  else if(b.dataset.open) openDetail(b.dataset.open);
  else if(b.dataset.zoom) openZoom(b.dataset.zoom);
  else if(b.dataset.go){ if(qs('#dlg').open) qs('#dlg').close(); location.hash=b.dataset.go;}
  else if(b.dataset.f){filter=filter===b.dataset.f?'todos':b.dataset.f;typeSel='';renderChips();loadPage(true);}
  else if('t' in b.dataset){typeSel=typeSel===b.dataset.t?'':b.dataset.t;filter='todos';renderChips();loadPage(true);}
  else if(b.dataset.tag){tagSel=tagSel===b.dataset.tag?'':b.dataset.tag;renderChips();loadPage(true);}
  else if(b.id==='totop') window.scrollTo({top:0,behavior:'smooth'});
  else if('close' in b.dataset){ qs('#dlg').close(); if('cart' in b.dataset) cartOpen(true); }
  else if(b.id==='openCart') cartOpen(true);
  else if(b.id==='closeCart') cartOpen(false);
  else if(b.id==='retry') init();
  else if(b.dataset.copy){
    const t=b.textContent, ok2=ok=>{b.textContent=ok?'¡Copiado!':'No se pudo'; setTimeout(()=>{b.textContent=t},1500);};
    try{navigator.clipboard.writeText(b.dataset.copy).then(()=>ok2(true),()=>ok2(false));}catch(err){ok2(false);}
  }
  else if(b.dataset.order){ const c=b.dataset.order; if(!cart[c]) setQty(c,1); if(qs('#dlg').open) qs('#dlg').close(); cartOpen(true); }
  else if(b.id==='newOrder'){ placed=null; renderCart(); }
  else if(b.id==='retryUp'&&pending&&!sending){ finishOrder(pending); }
});
qs('#scrim').addEventListener('click',()=>cartOpen(false));
qs('#dlg').addEventListener('click',e=>{if(e.target===qs('#dlg')) qs('#dlg').close();});
qs('#pick').addEventListener('click',e=>{if(e.target===qs('#pick')) qs('#pick').close();});
document.addEventListener('keydown',e=>{if(e.key==='Escape') cartOpen(false);});
qs('#q').addEventListener('input',reload);
qs('#hq').addEventListener('input',debounce(()=>{const v=qs('#hq').value.trim(); if(v.length>1) location.hash='buscar/'+encodeURIComponent(v);},500));
qs('#hq').addEventListener('keydown',e=>{if(e.key==='Enter'){const v=qs('#hq').value.trim(); if(v) location.hash='buscar/'+encodeURIComponent(v);}});
/* Si una foto no carga (origen caído, imagen rota) se muestra la tarjeta de color en su lugar. */
document.addEventListener('error',e=>{const im=e.target; if(!(im instanceof HTMLImageElement)||!im.dataset.ph) return;
  const p=P[im.dataset.ph]; const t=document.createElement('div'); t.innerHTML=p?ph0(p):'<div class="ph0" style="--h:260"><div><b>V</b></div></div>'; im.replaceWith(t.firstElementChild);},true);
document.addEventListener('load',e=>{const im=e.target; if(im instanceof HTMLImageElement&&im.classList.contains('fade')) im.classList.remove('fade');},true);
const toTop=qs('#totop'); window.addEventListener('scroll',()=>toTop.classList.toggle('on',window.scrollY>900),{passive:true});
qs('#sort').addEventListener('change',()=>loadPage(true));
document.addEventListener('input',e=>{
  const id=e.target.id||''; if(!id.startsWith('f-')||id==='f-website') return;
  const k=id.slice(2); if(k in F) F[k]=e.target.value;
});
document.addEventListener('change',e=>{
  if(e.target.name==='f-delivery'){ F.delivery=e.target.value; renderCart(); }
  else if(e.target.id==='f-province') F.province=e.target.value;
});
document.addEventListener('submit',e=>{ if(e.target.id==='orderForm'){ e.preventDefault(); submitOrder(); } });
window.addEventListener('hashchange',route);
document.addEventListener('click',e=>{ if(e.target.closest('#errRetry')){ qs('#err').hidden=true; loadPage(true); } });
if('IntersectionObserver' in window) new IntersectionObserver(es=>{if(es[0].isIntersecting&&cat&&!cat.made_to_order) loadPage(false);},{rootMargin:'600px'}).observe(qs('#more'));


/* ---------- formulario de litofanías: fotos por cara, encuadre, marco, tamaño y vista 3D con luz ---------- */
const LITHO={code:'vtx-02-001',shapes:null};
const lzNewFace=()=>({img:null,thumb:'',orig:null,ow:0,oh:0,zoom:1,ox:0,oy:0});
const LZ={step:1,shape:'rect',size:'P',faces:2,orient:'v',qty:1,light:true,active:0,theme:'',fd:[lzNewFace(),lzNewFace(),lzNewFace(),lzNewFace()],quote:null,rect:[],
  yaw:-0.6,pitch:0.28,auto:!(window.matchMedia&&window.matchMedia('(prefers-reduced-motion:reduce)').matches)};
const LZ_CLAMP=(v,a,b)=>Math.max(a,Math.min(b,v));
const LZ_NAMES={1:['Frente'],2:['Frente','Atrás'],4:['Frente','Derecha','Atrás','Izquierda']};
const lzShape=()=>LITHO.shapes.find(s=>s.id===LZ.shape)||LITHO.shapes[0];
const lzKey=()=>{const s=lzShape();return `${s.id}.${LZ.size}.${LZ.faces}`+(s.orient?'.'+LZ.orient:'');};
const lzFaceName=i=>`Cara ${i+1} · ${LZ_NAMES[LZ.faces][i]||''}`;
/* Medidas de la etiqueta ("13 x 18 cm" -> [13,18]; "16 cm" -> [16,16]); la orientación elegida decide cuál es el ancho. */
function lzDims(){
  const gg=lzGeo(LZ.shape,LZ.size,LZ.orient); if(gg) return [gg.ww/10,gg.wh/10];
  const s=lzShape(), z=s.sizes.find(x=>x.key===LZ.size)||s.sizes[0];
  const n=(z.label.match(/\d+/g)||['10']).map(Number); let a=n[0],b=n[1]||n[0];
  const w=Math.min(a,b); let h=Math.max(a,b);
  return s.orient&&LZ.orient==='h'?[h,w]:[w,h];
}
/* Geometría real del kit (STL "con-caja-9cmDepth_caja", en mm). Cada caja es la silueta completa del marco (caja = marco);
   la foto se ve por una VENTANA (12 mm de borde hasta el contorno exterior; en el corazón el borde de abajo es el pie). */
const LZ_WINMM={rect:{P:[92,142],M:[122,172],L:[142,192]},tematico:{P:[92,142],M:[122,172],L:[142,192]},cuadrado:{P:[92,92],M:[122,122],L:[142,142]},
  corazon:{P:[92,76.4],M:[122,102.8],L:[152,129.2]},ovalo:{P:[92,122],M:[122,172],L:[142,192]},circulo:{P:[92,92],M:[122,122],L:[152,152]},
  arco:{P:[92,122],M:[122,172],L:[142,192]},hexagono:{P:[90.8,78.6],M:[120.8,104.6],L:[150.8,130.6]}};
/* contornos exteriores (o) y ventanas (w) reales: polígonos centrados en el centro de la caja */
const LZ_POLY={"corazon":{"P":{"o":[-58.0,20.2,-57.5,26.2,-55.8,32.0,-53.0,37.4,-49.3,42.2,-44.8,46.3,-39.6,49.5,-34.0,51.8,-28.0,53.0,-22.0,53.1,-16.0,52.0,-10.3,49.9,-5.2,46.7,-0.7,42.6,3.6,45.4,8.6,48.9,14.1,51.4,20.0,52.9,26.0,53.1,32.0,52.3,37.8,50.4,43.1,47.5,47.9,43.7,51.8,39.1,54.9,33.9,57.0,28.2,57.9,22.2,57.7,16.1,56.4,10.2,54.0,4.6,50.9,-0.6,47.3,-5.5,43.2,-10.0,38.9,-14.2,34.4,-18.3,29.7,-22.3,30.0,-27.5,30.0,-33.6,30.0,-39.6,30.0,-45.7,30.0,-51.8,25.3,-53.2,19.2,-53.2,13.2,-53.2,7.1,-53.2,1.0,-53.2,-5.1,-53.2,-11.1,-53.2,-17.2,-53.2,-23.3,-53.2,-29.4,-53.2,-30.0,-47.7,-30.0,-41.7,-30.0,-35.6,-30.0,-29.5,-30.0,-23.4,-32.8,-19.6,-37.4,-15.6,-41.8,-11.4,-46.0,-7.0,-49.8,-2.3,-53.1,2.8,-55.7,8.3,-57.4,14.1],"w":[0.7,-34.1,-1.8,-32.6,-4.7,-29.2,-7.7,-25.9,-10.9,-22.8,-14.2,-19.8,-17.5,-16.9,-20.9,-14.0,-24.3,-11.1,-27.7,-8.2,-31.0,-5.2,-34.1,-2.1,-37.2,1.2,-40.0,4.6,-42.4,8.3,-44.4,12.3,-45.6,16.6,-46.0,21.0,-45.3,25.4,-43.7,29.6,-41.2,33.2,-38.0,36.3,-34.3,38.8,-30.2,40.4,-25.8,41.1,-21.4,40.9,-17.1,39.8,-13.2,37.7,-9.8,34.8,-7.0,31.3,-5.0,27.3,-4.0,23.0,-1.3,19.8,2.8,20.7,4.2,24.9,5.8,29.0,8.1,32.8,11.1,36.1,14.8,38.6,18.8,40.4,23.2,41.1,27.7,40.9,32.0,39.8,35.9,37.8,39.4,35.1,42.4,31.7,44.5,27.9,45.7,23.6,46.0,19.2,45.2,14.8,43.6,10.6,41.4,6.7,38.8,3.1,35.9,-0.2,32.8,-3.4,29.6,-6.5,26.3,-9.4,22.9,-12.3,19.5,-15.2,16.1,-18.1,12.8,-21.1,9.5,-24.1,6.4,-27.3,3.4,-30.6]},"M":{"o":[-73.0,26.3,-72.2,34.1,-69.9,41.6,-66.1,48.5,-61.1,54.5,-55.0,59.5,-48.1,63.3,-40.6,65.8,-32.9,66.7,-25.0,66.2,-17.5,64.0,-10.5,60.4,-4.3,55.5,0.8,51.7,6.3,57.3,12.8,61.8,20.0,64.9,27.7,66.5,35.5,66.6,43.2,65.1,50.5,62.2,57.2,57.9,62.9,52.6,67.6,46.2,70.9,39.1,72.7,31.5,72.9,23.6,71.5,15.9,68.8,8.5,65.0,1.6,60.3,-4.7,55.1,-10.6,49.5,-16.2,43.7,-21.4,37.7,-26.6,38.0,-29.4,39.0,-36.3,39.0,-44.1,39.0,-52.0,39.0,-59.9,38.0,-66.7,30.1,-66.7,22.3,-66.7,14.4,-66.7,6.5,-66.7,-1.3,-66.7,-9.2,-66.7,-17.1,-66.7,-25.0,-66.7,-32.8,-66.7,-39.0,-65.0,-39.0,-57.2,-39.0,-49.3,-39.0,-41.4,-39.0,-33.6,-35.3,-29.4,-39.8,-24.8,-45.7,-19.7,-51.5,-14.3,-57.0,-8.7,-62.0,-2.6,-66.4,3.9,-69.9,11.0,-72.2,18.5],"w":[-4.7,33.9,-3.2,28.2,2.1,27.2,4.3,32.5,6.3,38.1,9.4,43.1,13.3,47.5,18.1,51.0,23.5,53.4,29.3,54.6,35.2,54.5,41.0,53.2,46.4,50.8,51.2,47.3,55.3,43.0,58.4,38.0,60.3,32.4,61.0,26.6,60.3,20.7,58.6,15.0,55.9,9.7,52.6,4.8,48.8,0.3,44.8,-4.1,40.5,-8.2,36.1,-12.1,31.6,-16.0,27.1,-19.9,22.6,-23.7,18.2,-27.7,13.8,-31.7,9.6,-35.9,5.7,-40.3,2.0,-45.0,-1.2,-46.1,-4.7,-41.4,-8.6,-36.9,-12.8,-32.7,-17.1,-28.6,-21.5,-24.7,-26.0,-20.8,-30.5,-16.9,-35.0,-13.1,-39.5,-9.1,-43.8,-5.1,-47.9,-0.8,-51.7,3.7,-55.2,8.5,-58.0,13.7,-60.0,19.3,-61.0,25.1,-60.6,31.0,-59.0,36.7,-56.1,41.9,-52.2,46.4,-47.6,50.0,-42.3,52.7,-36.6,54.3,-30.7,54.7,-24.9,53.8,-19.4,51.7,-14.4,48.4,-10.2,44.2,-6.9,39.3]},"L":{"o":[-88.0,32.4,-87.0,42.0,-84.0,51.2,-79.2,59.6,-72.8,66.8,-65.2,72.7,-56.5,77.0,-47.2,79.6,-37.6,80.3,-28.0,78.9,-19.0,75.6,-10.8,70.6,-3.7,64.0,2.1,62.1,8.8,69.0,16.8,74.5,25.7,78.3,35.1,80.1,44.8,80.0,54.2,77.9,63.0,74.0,71.0,68.5,77.7,61.5,83.0,53.4,86.4,44.4,87.9,34.9,87.4,25.3,84.9,15.9,80.9,7.2,75.7,-1.0,69.6,-8.5,62.9,-15.5,55.8,-22.1,48.6,-28.5,41.2,-34.7,47.0,-36.2,48.0,-44.9,48.0,-54.5,48.0,-64.2,48.0,-73.9,44.8,-80.3,35.1,-80.3,25.4,-80.3,15.7,-80.3,6.1,-80.3,-3.6,-80.3,-13.3,-80.3,-22.9,-80.3,-32.6,-80.3,-42.3,-80.3,-48.0,-76.4,-48.0,-66.7,-48.0,-57.0,-48.0,-47.3,-48.0,-37.7,-39.9,-36.2,-46.7,-30.1,-54.0,-23.7,-61.1,-17.2,-67.9,-10.3,-74.2,-2.9,-79.7,5.0,-84.0,13.6,-86.9,22.8],"w":[-4.1,38.8,0.0,33.7,4.1,38.8,6.3,45.9,9.9,52.3,14.6,58.0,20.4,62.7,26.9,66.0,34.1,67.9,41.5,68.2,48.8,67.0,55.6,64.3,61.9,60.4,67.3,55.3,71.6,49.3,74.5,42.5,75.9,35.2,75.6,27.9,73.9,20.7,70.9,13.9,67.1,7.6,62.5,1.7,57.6,-3.8,52.3,-9.0,46.9,-14.0,41.3,-18.9,35.7,-23.7,30.1,-28.5,24.5,-33.4,19.0,-38.4,13.7,-43.5,8.7,-49.0,4.0,-54.7,-0.0,-60.9,-4.1,-54.7,-8.7,-49.0,-13.7,-43.5,-19.0,-38.3,-24.5,-33.4,-30.1,-28.5,-35.7,-23.7,-41.3,-18.9,-46.9,-14.0,-52.3,-9.0,-57.6,-3.8,-62.5,1.7,-67.1,7.6,-70.9,13.9,-73.9,20.7,-75.6,27.9,-75.9,35.3,-74.5,42.5,-71.6,49.3,-67.3,55.3,-61.9,60.4,-55.6,64.3,-48.7,67.0,-41.5,68.2,-34.1,67.9,-26.9,66.0,-20.3,62.7,-14.6,58.0,-9.9,52.3,-6.3,45.9]}},"ovalo":{"P":{"o":[-58.0,-0.1,-57.8,6.6,-57.0,13.3,-55.8,19.9,-54.1,26.3,-51.9,32.7,-49.2,38.8,-45.9,44.7,-42.2,50.2,-37.9,55.4,-33.1,60.0,-27.8,64.1,-22.0,67.6,-15.8,70.2,-9.4,72.0,-2.8,72.9,4.0,72.8,10.6,71.8,17.0,69.8,23.1,67.0,28.7,63.5,34.0,59.2,38.7,54.5,42.9,49.2,46.5,43.6,49.7,37.7,52.3,31.6,54.5,25.2,56.1,18.7,57.2,12.1,57.8,5.4,58.0,-1.3,57.6,-8.0,56.8,-14.7,55.5,-21.2,53.7,-27.7,51.4,-34.0,48.5,-40.1,45.2,-45.9,41.3,-51.3,36.9,-56.4,32.0,-61.0,30.0,-66.7,29.6,-73.0,22.9,-73.0,16.2,-73.0,9.5,-73.0,2.8,-73.0,-4.0,-73.0,-10.7,-73.0,-17.4,-73.0,-24.1,-73.0,-30.0,-72.2,-30.0,-65.5,-32.9,-60.2,-37.7,-55.5,-42.0,-50.4,-45.8,-44.8,-49.1,-39.0,-51.8,-32.9,-54.1,-26.5,-55.8,-20.1,-57.0,-13.5,-57.7,-6.8],"w":[-39.4,31.5,-37.0,36.2,-34.2,40.7,-31.1,44.9,-27.5,48.8,-23.6,52.3,-19.3,55.4,-14.6,57.8,-9.7,59.6,-4.5,60.7,0.8,61.0,6.0,60.5,11.1,59.2,16.0,57.2,20.6,54.5,24.8,51.3,28.6,47.7,32.0,43.7,35.1,39.4,37.7,34.8,40.0,30.1,41.9,25.2,43.4,20.1,44.6,15.0,45.4,9.8,45.9,4.5,46.0,-0.8,45.8,-6.0,45.2,-11.3,44.3,-16.5,43.0,-21.6,41.4,-26.6,39.4,-31.5,37.0,-36.2,34.2,-40.7,31.1,-44.9,27.5,-48.8,23.6,-52.3,19.3,-55.4,14.6,-57.8,9.7,-59.6,4.5,-60.7,-0.8,-61.0,-6.0,-60.5,-11.1,-59.2,-16.0,-57.2,-20.6,-54.5,-24.8,-51.3,-28.6,-47.7,-32.0,-43.7,-35.1,-39.4,-37.7,-34.8,-40.0,-30.1,-41.9,-25.2,-43.4,-20.1,-44.6,-15.0,-45.4,-9.8,-45.9,-4.5,-46.0,0.8,-45.8,6.0,-45.2,11.3,-44.3,16.5,-43.0,21.6,-41.4,26.6]},"M":{"o":[-73.0,-0.1,-72.7,8.7,-71.8,17.4,-70.4,26.1,-68.3,34.7,-65.6,43.0,-62.3,51.2,-58.3,59.0,-53.7,66.5,-48.4,73.5,-42.4,79.9,-35.7,85.6,-28.3,90.4,-20.3,94.2,-11.9,96.7,-3.2,97.9,5.6,97.7,14.2,96.1,22.5,93.3,30.3,89.2,37.5,84.2,44.1,78.3,49.9,71.7,55.0,64.5,59.5,57.0,63.3,49.0,66.4,40.8,68.9,32.4,70.8,23.8,72.1,15.1,72.8,6.3,73.0,-2.5,72.5,-11.3,71.5,-20.0,69.8,-28.6,67.6,-37.1,64.7,-45.5,61.2,-53.5,57.1,-61.3,52.2,-68.6,46.7,-75.5,40.5,-81.7,39.0,-89.8,38.4,-98.0,29.6,-98.0,20.8,-98.0,12.0,-98.0,3.2,-98.0,-5.6,-98.0,-14.4,-98.0,-23.2,-98.0,-32.0,-98.0,-39.0,-96.2,-39.0,-87.4,-42.2,-80.1,-48.3,-73.7,-53.6,-66.7,-58.3,-59.2,-62.2,-51.4,-65.6,-43.2,-68.3,-34.9,-70.3,-26.3,-71.8,-17.6,-72.7,-8.9],"w":[-11.7,84.4,-4.6,85.7,2.7,85.9,9.9,84.9,16.8,82.7,23.3,79.4,29.3,75.4,34.8,70.6,39.7,65.2,44.0,59.4,47.8,53.3,51.1,46.8,53.9,40.1,56.2,33.2,58.1,26.2,59.5,19.0,60.4,11.8,60.9,4.6,61.0,-2.7,60.6,-9.9,59.8,-17.1,58.5,-24.3,56.8,-31.4,54.6,-38.3,51.9,-45.0,48.8,-51.6,45.1,-57.8,40.9,-63.8,36.1,-69.2,30.8,-74.2,24.9,-78.4,18.5,-81.9,11.7,-84.4,4.6,-85.7,-2.7,-85.9,-9.9,-84.9,-16.8,-82.7,-23.3,-79.4,-29.3,-75.4,-34.8,-70.6,-39.7,-65.2,-44.0,-59.4,-47.8,-53.3,-51.1,-46.8,-53.9,-40.1,-56.2,-33.2,-58.1,-26.2,-59.5,-19.0,-60.4,-11.8,-60.9,-4.6,-61.0,2.7,-60.6,9.9,-59.8,17.2,-58.5,24.3,-56.8,31.4,-54.6,38.3,-51.9,45.0,-48.8,51.6,-45.1,57.8,-40.9,63.8,-36.1,69.2,-30.8,74.2,-24.9,78.4,-18.5,81.9]},"L":{"o":[-83.0,-0.1,-82.7,9.7,-81.6,19.5,-79.9,29.2,-77.5,38.7,-74.4,48.0,-70.5,57.0,-65.9,65.7,-60.6,73.9,-54.5,81.6,-47.6,88.6,-39.9,94.8,-31.6,99.9,-22.6,103.9,-13.2,106.6,-3.4,107.9,6.4,107.7,16.1,106.0,25.4,102.9,34.2,98.5,42.3,93.0,49.7,86.6,56.4,79.4,62.3,71.5,67.4,63.1,71.8,54.3,75.4,45.2,78.3,35.8,80.5,26.2,82.0,16.5,82.8,6.7,83.0,-3.1,82.4,-12.9,81.2,-22.6,79.2,-32.3,76.6,-41.7,73.2,-50.9,69.1,-59.9,64.3,-68.4,58.7,-76.5,52.3,-84.0,45.2,-90.7,45.0,-100.4,42.7,-108.0,32.9,-108.0,23.1,-108.0,13.3,-108.0,3.4,-108.0,-6.4,-108.0,-16.2,-108.0,-26.0,-108.0,-35.9,-108.0,-45.0,-107.3,-45.0,-97.5,-47.4,-88.7,-54.3,-81.8,-60.5,-74.1,-65.8,-65.9,-70.4,-57.2,-74.3,-48.2,-77.5,-38.9,-79.9,-29.4,-81.6,-19.7,-82.6,-9.9],"w":[70.7,9.0,71.0,0.8,70.8,-7.5,70.0,-15.7,68.8,-23.8,67.0,-31.8,64.6,-39.7,61.7,-47.4,58.2,-54.9,54.1,-62.1,49.4,-68.8,44.1,-75.1,38.2,-80.9,31.7,-85.9,24.6,-90.0,17.0,-93.2,9.0,-95.2,0.8,-96.0,-7.4,-95.5,-15.5,-93.7,-23.2,-90.7,-30.4,-86.7,-37.0,-81.9,-43.0,-76.3,-48.5,-70.1,-53.3,-63.4,-57.5,-56.3,-61.1,-48.9,-64.1,-41.2,-66.6,-33.3,-68.5,-25.3,-69.8,-17.2,-70.7,-9.0,-71.0,-0.8,-70.8,7.5,-70.0,15.7,-68.8,23.8,-67.0,31.8,-64.6,39.7,-61.7,47.4,-58.2,54.9,-54.1,62.1,-49.4,68.8,-44.1,75.1,-38.2,80.9,-31.7,85.9,-24.6,90.0,-17.0,93.2,-9.0,95.2,-0.8,96.0,7.4,95.5,15.5,93.7,23.2,90.7,30.4,86.7,37.0,81.9,43.0,76.3,48.5,70.1,53.3,63.4,57.5,56.3,61.1,48.9,64.1,41.2,66.6,33.4,68.5,25.3,69.8,17.2]}},"circulo":{"P":{"o":[-58.0,-0.1,-57.7,5.8,-56.8,11.6,-55.3,17.4,-53.3,22.9,-50.7,28.2,-47.6,33.2,-43.9,37.9,-39.9,42.1,-35.4,46.0,-30.5,49.3,-25.3,52.2,-19.9,54.5,-14.3,56.2,-8.5,57.4,-2.6,57.9,3.3,57.9,9.2,57.3,15.0,56.0,20.6,54.2,26.0,51.9,31.1,48.9,35.9,45.5,40.4,41.6,44.4,37.3,48.0,32.6,51.0,27.6,53.6,22.2,55.6,16.7,57.0,10.9,57.8,5.1,58.0,-0.8,57.6,-6.7,56.6,-12.5,55.1,-18.2,52.9,-23.7,50.2,-29.0,47.0,-34.0,43.3,-38.6,39.2,-42.8,34.6,-46.5,30.0,-50.0,30.0,-55.9,26.2,-58.0,20.3,-58.0,14.4,-58.0,8.5,-58.0,2.6,-58.0,-3.3,-58.0,-9.2,-58.0,-15.1,-58.0,-21.0,-58.0,-26.9,-58.0,-30.0,-55.1,-30.3,-49.4,-35.2,-46.1,-39.7,-42.3,-43.8,-38.0,-47.4,-33.4,-50.6,-28.4,-53.2,-23.1,-55.3,-17.5,-56.8,-11.8,-57.7,-6.0],"w":[-42.2,-18.3,-43.8,-14.1,-45.0,-9.7,-45.7,-5.3,-46.0,-0.8,-45.8,3.8,-45.3,8.2,-44.2,12.6,-42.8,16.9,-40.9,21.0,-38.7,24.9,-36.0,28.6,-33.1,32.0,-29.8,35.1,-26.2,37.8,-22.3,40.2,-18.3,42.2,-14.1,43.8,-9.7,45.0,-5.3,45.7,-0.8,46.0,3.8,45.8,8.2,45.3,12.6,44.2,16.9,42.8,21.0,40.9,24.9,38.7,28.6,36.0,32.0,33.1,35.1,29.8,37.8,26.2,40.2,22.3,42.2,18.3,43.8,14.1,45.0,9.7,45.7,5.3,46.0,0.8,45.8,-3.8,45.3,-8.2,44.2,-12.6,42.8,-16.9,40.9,-21.0,38.7,-24.9,36.0,-28.6,33.1,-32.0,29.8,-35.1,26.2,-37.8,22.3,-40.2,18.3,-42.2,14.1,-43.8,9.7,-45.0,5.3,-45.7,0.8,-46.0,-3.8,-45.8,-8.2,-45.3,-12.6,-44.2,-16.9,-42.8,-21.0,-40.9,-24.9,-38.7,-28.6,-36.0,-32.0,-33.1,-35.1,-29.8,-37.8,-26.2,-40.2,-22.3]},"M":{"o":[-73.0,-0.1,-72.6,7.3,-71.5,14.7,-69.6,21.9,-67.0,28.9,-63.7,35.6,-59.8,41.9,-55.2,47.8,-50.0,53.1,-44.4,58.0,-38.2,62.2,-31.7,65.8,-24.8,68.6,-17.7,70.8,-10.4,72.3,-3.0,72.9,4.5,72.9,11.9,72.0,19.2,70.4,26.2,68.1,33.0,65.1,39.5,61.4,45.5,57.0,51.1,52.1,56.2,46.6,60.6,40.7,64.5,34.3,67.6,27.5,70.1,20.5,71.8,13.2,72.8,5.8,73.0,-1.6,72.4,-9.0,71.1,-16.4,69.1,-23.5,66.3,-30.4,62.9,-37.0,58.8,-43.3,54.1,-49.0,48.8,-54.3,43.0,-59.0,39.0,-64.3,39.0,-71.8,32.8,-73.0,25.3,-73.0,17.9,-73.0,10.4,-73.0,3.0,-73.0,-4.5,-73.0,-11.9,-73.0,-19.4,-73.0,-26.8,-73.0,-34.3,-73.0,-39.0,-70.3,-39.0,-62.8,-44.2,-58.1,-49.9,-53.3,-55.1,-47.9,-59.7,-42.1,-63.6,-35.8,-67.0,-29.1,-69.6,-22.1,-71.5,-14.9,-72.6,-7.5],"w":[-45.2,41.0,-41.0,45.2,-36.3,49.0,-31.4,52.3,-26.1,55.1,-20.6,57.4,-14.8,59.2,-9.0,60.3,-3.0,60.9,3.0,60.9,9.0,60.3,14.8,59.2,20.6,57.4,26.1,55.1,31.4,52.3,36.3,49.0,41.0,45.2,45.2,41.0,49.0,36.3,52.3,31.4,55.1,26.1,57.4,20.6,59.2,14.8,60.3,9.0,60.9,3.0,60.9,-3.0,60.3,-9.0,59.2,-14.8,57.4,-20.5,55.1,-26.1,52.3,-31.4,49.0,-36.3,45.2,-41.0,41.0,-45.2,36.3,-49.0,31.4,-52.3,26.1,-55.1,20.6,-57.4,14.8,-59.2,9.0,-60.3,3.0,-60.9,-3.0,-60.9,-9.0,-60.3,-14.8,-59.2,-20.6,-57.4,-26.1,-55.1,-31.4,-52.3,-36.3,-49.0,-41.0,-45.2,-45.2,-41.0,-49.0,-36.3,-52.3,-31.4,-55.1,-26.1,-57.4,-20.5,-59.2,-14.8,-60.3,-9.0,-60.9,-3.0,-60.9,3.0,-60.3,9.0,-59.2,14.8,-57.4,20.6,-55.1,26.1,-52.3,31.4,-49.0,36.3]},"L":{"o":[-88.0,-0.1,-87.5,8.9,-86.2,17.8,-83.9,26.5,-80.8,34.9,-76.8,43.0,-72.0,50.6,-66.5,57.7,-60.2,64.2,-53.4,70.0,-45.9,75.0,-38.0,79.3,-29.8,82.8,-21.1,85.4,-12.3,87.1,-3.4,87.9,5.6,87.8,14.6,86.8,23.4,84.8,31.9,82.0,40.1,78.3,47.9,73.8,55.2,68.6,61.9,62.6,67.9,55.9,73.3,48.7,77.9,41.0,81.7,32.8,84.6,24.3,86.6,15.5,87.8,6.6,88.0,-2.4,87.3,-11.3,85.6,-20.2,83.1,-28.8,79.8,-37.2,75.6,-45.1,70.6,-52.6,64.8,-59.5,58.4,-65.8,51.4,-71.4,48.0,-78.7,48.0,-87.7,39.3,-88.0,30.3,-88.0,21.4,-88.0,12.4,-88.0,3.4,-88.0,-5.6,-88.0,-14.6,-88.0,-23.6,-88.0,-32.6,-88.0,-41.6,-88.0,-48.0,-85.4,-48.0,-76.4,-53.2,-70.1,-60.1,-64.3,-66.3,-57.8,-71.9,-50.7,-76.7,-43.1,-80.7,-35.1,-83.9,-26.7,-86.1,-18.0,-87.5,-9.1],"w":[47.2,59.5,52.8,54.6,57.9,49.2,62.5,43.2,66.4,36.9,69.7,30.2,72.4,23.2,74.3,16.0,75.5,8.7,76.0,1.2,75.7,-6.2,74.8,-13.6,73.1,-20.9,70.7,-27.9,67.6,-34.7,63.9,-41.2,59.5,-47.2,54.6,-52.8,49.2,-57.9,43.2,-62.5,36.9,-66.4,30.2,-69.7,23.2,-72.4,16.0,-74.3,8.7,-75.5,1.2,-76.0,-6.2,-75.7,-13.6,-74.8,-20.9,-73.1,-27.9,-70.7,-34.7,-67.6,-41.2,-63.9,-47.2,-59.5,-52.8,-54.6,-57.9,-49.2,-62.5,-43.2,-66.4,-36.9,-69.7,-30.2,-72.4,-23.2,-74.3,-16.0,-75.5,-8.7,-76.0,-1.2,-75.7,6.2,-74.8,13.6,-73.1,20.9,-70.7,27.9,-67.6,34.7,-63.9,41.2,-59.5,47.2,-54.6,52.9,-49.2,57.9,-43.2,62.5,-36.9,66.4,-30.2,69.7,-23.2,72.4,-16.0,74.3,-8.7,75.5,-1.2,76.0,6.2,75.7,13.6,74.8,20.9,73.1,27.9,70.7,34.7,67.6,41.2,63.9]}},"arco":{"P":{"o":[-58.0,-65.0,-58.0,-57.7,-58.0,-50.4,-58.0,-43.1,-58.0,-35.8,-58.0,-28.5,-58.0,-21.2,-58.0,-13.9,-58.0,-6.6,-58.0,0.7,-58.0,8.0,-58.0,15.3,-57.5,22.6,-56.1,29.8,-53.8,36.7,-50.6,43.3,-46.7,49.4,-42.0,55.0,-36.6,60.0,-30.7,64.2,-24.3,67.7,-17.5,70.3,-10.4,72.1,-3.2,72.9,4.1,72.9,11.4,71.9,18.4,70.0,25.2,67.2,31.5,63.7,37.4,59.3,42.7,54.3,47.3,48.6,51.1,42.4,54.2,35.8,56.3,28.8,57.6,21.6,58.0,14.3,58.0,7.0,58.0,-0.3,58.0,-7.6,58.0,-14.9,58.0,-22.2,58.0,-29.5,58.0,-36.8,58.0,-44.1,58.0,-51.4,58.0,-58.7,57.9,-66.0,54.1,-71.9,47.0,-73.0,39.7,-73.0,32.4,-73.0,25.1,-73.0,17.8,-73.0,10.5,-73.0,3.2,-73.0,-4.1,-73.0,-11.4,-73.0,-18.8,-73.0,-26.1,-73.0,-33.4,-73.0,-40.7,-73.0,-48.0,-73.0,-54.9,-71.3],"w":[46.0,15.0,46.0,8.9,46.0,2.8,46.0,-3.2,46.0,-9.3,46.0,-15.4,46.0,-21.4,46.0,-27.5,46.0,-33.6,46.0,-39.7,46.0,-45.7,46.0,-51.8,46.0,-57.9,43.1,-61.0,37.0,-61.0,30.9,-61.0,24.8,-61.0,18.8,-61.0,12.7,-61.0,6.6,-61.0,0.6,-61.0,-5.5,-61.0,-11.6,-61.0,-17.6,-61.0,-23.7,-61.0,-29.8,-61.0,-35.9,-61.0,-41.9,-61.0,-46.0,-59.0,-46.0,-52.9,-46.0,-46.9,-46.0,-40.8,-46.0,-34.7,-46.0,-28.7,-46.0,-22.6,-46.0,-16.5,-46.0,-10.4,-46.0,-4.4,-46.0,1.7,-46.0,7.8,-46.0,13.8,-45.7,19.9,-44.7,25.9,-42.9,31.7,-40.3,37.2,-37.0,42.3,-33.1,46.9,-28.6,51.0,-23.7,54.4,-18.3,57.2,-12.5,59.3,-6.6,60.5,-0.6,61.0,5.5,60.7,11.5,59.5,17.2,57.7,22.7,55.0,27.7,51.7,32.3,47.7,36.4,43.2,39.7,38.1,42.4,32.7,44.4,27.0,45.6,21.0]},"M":{"o":[-73.0,-90.0,-73.0,-80.4,-73.0,-70.8,-73.0,-61.2,-73.0,-51.6,-73.0,-42.0,-73.0,-32.4,-73.0,-22.8,-73.0,-13.2,-73.0,-3.6,-73.0,6.0,-73.0,15.6,-73.0,25.2,-72.3,34.8,-70.4,44.2,-67.3,53.3,-63.0,61.8,-57.6,69.8,-51.3,77.0,-44.0,83.2,-36.0,88.5,-27.4,92.7,-18.2,95.7,-8.8,97.5,0.8,98.0,10.3,97.3,19.7,95.3,28.8,92.1,37.3,87.7,45.2,82.3,52.3,75.9,58.6,68.6,63.8,60.5,67.9,51.9,70.8,42.7,72.5,33.3,73.0,23.7,73.0,14.1,73.0,4.5,73.0,-5.1,73.0,-14.7,73.0,-24.3,73.0,-33.9,73.0,-43.5,73.0,-53.1,73.0,-62.7,73.0,-72.3,73.0,-81.9,72.9,-91.5,66.4,-97.9,56.8,-98.0,47.2,-98.0,37.6,-98.0,28.0,-98.0,18.4,-98.0,8.8,-98.0,-0.8,-98.0,-10.4,-98.0,-20.0,-98.0,-29.6,-98.0,-39.2,-98.0,-48.8,-98.0,-58.4,-98.0,-67.9,-97.5],"w":[-30.9,77.6,-23.4,81.3,-15.5,84.0,-7.3,85.6,1.0,86.0,9.4,85.3,17.5,83.4,25.4,80.5,32.7,76.5,39.4,71.5,45.4,65.7,50.6,59.1,54.8,51.9,57.9,44.1,60.0,36.0,60.9,27.7,61.0,19.3,61.0,11.0,61.0,2.6,61.0,-5.8,61.0,-14.1,61.0,-22.5,61.0,-30.9,61.0,-39.2,61.0,-47.6,61.0,-56.0,61.0,-64.3,61.0,-72.7,61.0,-81.1,57.5,-86.0,49.2,-86.0,40.8,-86.0,32.4,-86.0,24.1,-86.0,15.7,-86.0,7.3,-86.0,-1.0,-86.0,-9.4,-86.0,-17.8,-86.0,-26.1,-86.0,-34.5,-86.0,-42.9,-86.0,-51.3,-86.0,-59.6,-86.0,-61.0,-79.0,-61.0,-70.6,-61.0,-62.3,-61.0,-53.9,-61.0,-45.5,-61.0,-37.2,-61.0,-28.8,-61.0,-20.4,-61.0,-12.1,-61.0,-3.7,-61.0,4.7,-61.0,13.1,-61.0,21.4,-60.8,29.8,-59.6,38.1,-57.2,46.1,-53.8,53.7,-49.4,60.8,-44.0,67.2,-37.8,72.8]},"L":{"o":[-83.0,-100.0,-83.0,-89.3,-83.0,-78.6,-83.0,-67.8,-83.0,-57.1,-83.0,-46.4,-83.0,-35.7,-83.0,-25.0,-83.0,-14.3,-83.0,-3.5,-83.0,7.2,-83.0,17.9,-82.9,28.6,-81.8,39.2,-79.2,49.7,-75.4,59.7,-70.3,69.1,-64.1,77.8,-56.7,85.6,-48.5,92.4,-39.4,98.1,-29.7,102.5,-19.4,105.7,-8.9,107.5,1.8,108.0,12.5,107.1,23.0,104.8,33.0,101.1,42.6,96.3,51.4,90.2,59.3,83.0,66.3,74.9,72.2,65.9,76.9,56.3,80.3,46.1,82.3,35.6,83.0,24.9,83.0,14.2,83.0,3.5,83.0,-7.2,83.0,-17.9,83.0,-28.6,83.0,-39.4,83.0,-50.1,83.0,-60.8,83.0,-71.5,83.0,-82.2,83.0,-92.9,82.2,-103.5,73.2,-108.0,62.5,-108.0,51.8,-108.0,41.0,-108.0,30.3,-108.0,19.6,-108.0,8.9,-108.0,-1.8,-108.0,-12.5,-108.0,-23.3,-108.0,-34.0,-108.0,-44.7,-108.0,-55.4,-108.0,-66.1,-108.0,-76.8,-107.8],"w":[-17.3,93.9,-7.9,95.6,1.5,96.0,11.0,95.1,20.2,93.1,29.1,89.8,37.5,85.3,45.2,79.8,52.1,73.3,58.0,65.9,63.0,57.8,66.8,49.1,69.4,40.0,70.8,30.6,71.0,21.2,71.0,11.7,71.0,2.2,71.0,-7.3,71.0,-16.8,71.0,-26.3,71.0,-35.8,71.0,-45.2,71.0,-54.7,71.0,-64.2,71.0,-73.7,71.0,-83.2,71.0,-92.7,64.9,-96.0,55.4,-96.0,45.9,-96.0,36.4,-96.0,26.9,-96.0,17.4,-96.0,7.9,-96.0,-1.5,-96.0,-11.0,-96.0,-20.5,-96.0,-30.0,-96.0,-39.5,-96.0,-49.0,-96.0,-58.5,-96.0,-67.9,-96.0,-71.0,-89.6,-71.0,-80.1,-71.0,-70.6,-71.0,-61.1,-71.0,-51.6,-71.0,-42.1,-71.0,-32.7,-71.0,-23.2,-71.0,-13.7,-71.0,-4.2,-71.0,5.3,-71.0,14.8,-71.0,24.2,-70.5,33.7,-68.7,43.0,-65.7,52.0,-61.5,60.5,-56.2,68.4,-49.9,75.5,-42.8,81.7,-34.8,86.9,-26.3,91.0]}},"hexagono":{"P":{"o":[-58.0,0.0,-56.3,5.1,-53.5,9.9,-50.7,14.7,-48.0,19.5,-45.2,24.3,-42.5,29.0,-39.7,33.8,-37.0,38.6,-34.2,43.4,-31.4,48.1,-26.9,51.1,-21.4,51.3,-15.9,51.3,-10.4,51.3,-4.8,51.3,0.7,51.3,6.2,51.3,11.7,51.3,17.2,51.3,22.7,51.3,28.2,50.6,32.1,47.0,34.9,42.2,37.6,37.4,40.4,32.6,43.2,27.9,45.9,23.1,48.7,18.3,51.4,13.5,54.2,8.8,56.9,4.0,57.9,-1.3,55.6,-6.3,52.8,-11.1,50.1,-15.9,47.3,-20.7,44.6,-25.4,41.8,-30.2,39.0,-35.0,36.3,-39.8,33.5,-44.5,30.5,-49.1,26.9,-51.3,21.4,-51.3,15.9,-51.3,10.4,-51.3,4.8,-51.3,-0.7,-51.3,-6.2,-51.3,-11.7,-51.3,-17.2,-51.3,-22.7,-51.3,-28.3,-51.3,-31.4,-48.1,-34.2,-43.4,-37.0,-38.6,-39.7,-33.8,-42.5,-29.0,-45.2,-24.3,-48.0,-19.5,-50.7,-14.7,-53.5,-9.9,-56.3,-5.1],"w":[-45.4,0.0,-37.8,13.1,-22.7,39.3,-7.6,39.3,22.7,39.3,30.3,26.2,45.4,0.0,37.8,-13.1,22.7,-39.3,7.6,-39.3,-22.7,-39.3,-30.3,-26.2]},"M":{"o":[-73.0,0.0,-70.5,6.4,-67.1,12.4,-63.6,18.4,-60.1,24.4,-56.6,30.5,-53.2,36.5,-49.7,42.5,-46.2,48.5,-42.8,54.5,-39.3,60.6,-33.6,64.2,-26.7,64.3,-19.7,64.3,-12.8,64.3,-5.8,64.3,1.1,64.3,8.1,64.3,15.0,64.3,22.0,64.3,28.9,64.3,35.8,63.6,40.4,58.6,43.9,52.6,47.4,46.6,50.8,40.6,54.3,34.5,57.8,28.5,61.2,22.5,64.7,16.5,68.2,10.5,71.7,4.4,72.7,-2.2,69.4,-8.3,65.9,-14.4,62.5,-20.4,59.0,-26.4,55.5,-32.4,52.0,-38.4,48.6,-44.5,45.1,-50.5,41.6,-56.5,39.0,-62.7,33.6,-64.3,26.7,-64.3,19.7,-64.3,12.8,-64.3,5.8,-64.3,-1.1,-64.3,-8.1,-64.3,-15.0,-64.3,-22.0,-64.3,-28.9,-64.3,-35.9,-64.3,-39.3,-60.6,-42.8,-54.5,-46.2,-48.5,-49.7,-42.5,-53.2,-36.5,-56.6,-30.5,-60.1,-24.4,-63.6,-18.4,-67.1,-12.4,-70.5,-6.4],"w":[60.4,0.0,50.3,-17.4,30.2,-52.3,10.1,-52.3,-30.2,-52.3,-40.3,-34.9,-60.4,0.0,-50.3,17.4,-30.2,52.3,-10.1,52.3,30.2,52.3,40.3,34.9]},"L":{"o":[-88.0,0.0,-84.8,7.6,-80.6,14.9,-76.4,22.2,-72.2,29.4,-68.0,36.7,-63.9,44.0,-59.7,51.2,-55.5,58.5,-51.3,65.8,-47.1,73.0,-40.3,77.3,-31.9,77.3,-23.5,77.3,-15.1,77.3,-6.7,77.3,1.7,77.3,10.1,77.3,18.4,77.3,26.8,77.3,35.2,77.3,43.5,76.5,48.7,70.1,52.9,62.9,57.1,55.6,61.3,48.3,65.5,41.1,69.7,33.8,73.9,26.5,78.1,19.3,82.3,12.0,86.5,4.7,87.3,-3.2,83.2,-10.5,79.0,-17.8,74.8,-25.1,70.6,-32.3,66.4,-39.6,62.2,-46.9,58.0,-54.1,53.8,-61.4,49.6,-68.7,48.0,-76.6,40.3,-77.3,31.9,-77.3,23.5,-77.3,15.1,-77.3,6.7,-77.3,-1.7,-77.3,-10.1,-77.3,-18.4,-77.3,-26.8,-77.3,-35.2,-77.3,-43.6,-77.3,-48.0,-73.3,-51.3,-65.8,-55.5,-58.5,-59.7,-51.2,-63.9,-44.0,-68.0,-36.7,-72.2,-29.4,-76.4,-22.2,-80.6,-14.9,-84.8,-7.6],"w":[-37.7,65.3,-12.6,65.3,37.7,65.3,50.3,43.5,75.4,0.0,62.8,-21.8,37.7,-65.3,12.6,-65.3,-37.7,-65.3,-50.3,-43.5,-75.4,0.0,-62.8,21.8]}}};
const lzPairs=a=>{const r=[]; for(let i=0;i<a.length;i+=2) r.push([a[i],a[i+1]]); return r;};
const LZ_GEO={};
/* Devuelve {o: contorno exterior, w: ventana, ww, wh: ancho y alto de la ventana (mm), ob: [minx,miny,maxx,maxy] de la caja};
   todo relativo al centro de la ventana (y hacia arriba). null = sin datos (placa curva). */
function lzGeo(shape,size,orient){
  const k=shape+'.'+size+'.'+orient; if(k in LZ_GEO) return LZ_GEO[k];
  const sh=LITHO.shapes&&LITHO.shapes.find(x=>x.id===shape), tb=LZ_WINMM[shape]&&LZ_WINMM[shape][size];
  if(!tb) return LZ_GEO[k]=null;
  const horiz=!!(sh&&sh.orient&&orient==='h'), pd=LZ_POLY[shape]&&LZ_POLY[shape][size];
  let o,w;
  if(pd){o=lzPairs(pd.o); w=lzPairs(pd.w); if(horiz){const r=q=>[q[1],-q[0]]; o=o.map(r); w=w.map(r);}}
  else{
    let [a,b]=tb; if(horiz){const t=a; a=b; b=t;}
    const ra=a/2, rb=b/2; w=[[-ra,-rb],[ra,-rb],[ra,rb],[-ra,rb]]; o=[[-ra-12,-rb-12],[ra+12,-rb-12],[ra+12,rb+12],[-ra-12,rb+12]];
  }
  const xs=w.map(q=>q[0]), ys=w.map(q=>q[1]), cx=(Math.min(...xs)+Math.max(...xs))/2, cy=(Math.min(...ys)+Math.max(...ys))/2;
  w=w.map(q=>[q[0]-cx,q[1]-cy]); o=o.map(q=>[q[0]-cx,q[1]-cy]);
  const wx=w.map(q=>q[0]), wy=w.map(q=>q[1]), ox=o.map(q=>q[0]), oy=o.map(q=>q[1]);
  return LZ_GEO[k]={o,w,ww:Math.max(...wx)-Math.min(...wx),wh:Math.max(...wy)-Math.min(...wy),ob:[Math.min(...ox),Math.min(...oy),Math.max(...ox),Math.max(...oy)]};
}
/* Geometría de la cara i (en 4 caras, derecha e izquierda son rectángulos fondo × alto). */
function lzFaceGeo(i){
  const g=lzGeo(LZ.shape,LZ.size,LZ.orient);
  if(!g) return null;
  if(LZ.faces===4&&i%2===1){const hw=lzDepth()*5, hh=g.wh/2; return {o:[[-hw-12,-hh-12],[hw+12,-hh-12],[hw+12,hh+12],[-hw-12,hh+12]],w:[[-hw,-hh],[hw,-hh],[hw,hh],[-hw,hh]],ww:hw*2,wh:g.wh,ob:[-hw-12,-hh-12,hw+12,hh+12]};}
  return g;
}
/* Fondo de la caja: 1 o 2 caras = 9 cm; 4 caras = 10, 13 o 15 cm según P, M o L. */
const lzDepth=()=>LZ.faces===4?({P:10,M:13,L:15}[LZ.size]||10):9;
/* 4 caras solo existe como STL en el rectángulo P (10 x 15 cm) vertical del kit. */
const lzOk4=(shape,size,orient)=>shape==='rect'&&size==='P'&&orient!=='h';
const lzIdx=()=>({1:0,2:1,4:2}[LZ.faces]);
const lzCaras=n=>n===1?'1 cara':n+' caras';
/* En 4 caras, la derecha y la izquierda miden fondo × alto; frente y atrás, ancho × alto. */
function lzFaceDims(i){const [w,h]=lzDims(); return LZ.faces===4&&i%2===1?[lzDepth(),h]:[w,h];}
async function lzLoad(){
  if(LITHO.shapes) return;
  const r=await api('/litho'); LITHO.shapes=r.shapes; LITHO.code=r.code;
}
const lzHas=i=>!!LZ.fd[i].img;
/* Acordeón de los 4 pasos: siempre uno abierto; los cerrados muestran el valor elegido. */
const lzHead=(n,t)=>`<legend><button type="button" class="lz-sh" data-lz-step="${n}" aria-expanded="${LZ.step===n}" aria-controls="lzs${n}"><b>${n}</b><span class="lz-st">${t}</span><em class="lz-sv"></em><i class="lz-ch" aria-hidden="true"></i></button></legend>`;
function lzStepValue(n){
  const s=lzShape(), z=s.sizes.find(x=>x.key===LZ.size)||s.sizes[0];
  if(n===1) return lzCaras(LZ.faces);
  if(n===2){const k=[...Array(LZ.faces)].filter((_,i)=>lzHas(i)).length; return `${k} de ${LZ.faces} fotos`;}
  if(n===3) return s.name+(s.orient?(LZ.orient==='h'?' · horizontal':' · vertical'):'')+(s.id==='tematico'&&LZ.theme.trim()?' · '+LZ.theme.trim().slice(0,24):'');
  return `${z.key} ${z.label}`;
}
function lzSteps(){
  document.querySelectorAll('.lz-step').forEach(f=>{
    const n=Number(f.dataset.step), open=LZ.step===n, b=f.querySelector('.lz-sh'), body=f.querySelector('.lz-sb');
    f.classList.toggle('open',open); b.setAttribute('aria-expanded',open); body.hidden=!open; body.id='lzs'+n;
    f.querySelector('.lz-sv').textContent=lzStepValue(n);
  });
}
function renderLito(){
  const box=qs('#litoForm'); if(!box) return;
  if(!LITHO.shapes){box.innerHTML='<p class="empty">Cargando…</p>'; lzLoad().then(renderLito).catch(()=>{box.innerHTML='<p class="empty">No pudimos cargar el formulario. Recargá la página.</p>';}); return;}
  const s=lzShape(); if(!s.sizes.some(z=>z.key===LZ.size)) LZ.size='P';
  if(LZ.active>=LZ.faces) LZ.active=0;
  const any=LZ.fd.some(f=>f.img);
  const faces=[...Array(LZ.faces)].map((_,i)=>{
    const f=LZ.fd[i], others=[...Array(LZ.faces)].map((_,j)=>j).filter(j=>j!==i&&lzHas(j));
    return `<div class="lz-face">
      <button type="button" class="lz-thumb" data-lz-pick="${i}" aria-pressed="${i===LZ.active}" aria-label="Acomodar ${esc(lzFaceName(i))}">${f.img?`<img src="${f.thumb}" alt="">`:'<span>Sin foto</span>'}</button>
      <div class="lz-fb"><b>${esc(lzFaceName(i))}</b>
        <div class="lz-acts">
          <label class="lz-file"><input type="file" data-lz-file="${i}" accept="image/*" aria-label="Foto de ${esc(lzFaceName(i))}"><span>${f.img?'Cambiar':'Elegir foto'}</span></label>
          ${f.img?`<button type="button" class="lz-mini" data-lz-del="${i}">Quitar</button>`:''}
          ${others.length?`<select class="lz-mini" data-lz-copy="${i}" aria-label="Copiar foto a ${esc(lzFaceName(i))}"><option value="">Copiar de…</option>${others.map(j=>`<option value="${j}">Cara ${j+1}</option>`).join('')}</select>`:''}
        </div></div></div>`;}).join('');
  const f0=LZ.fd[LZ.active];
  box.innerHTML=`<div class="lz">
  <div class="lz-form">
    <fieldset class="lz-step" data-step="1">${lzHead(1,'Cantidad de caras')}<div class="lz-sb">
      <div class="lz-opts" role="group" aria-label="Caras">${[1,2,4].map(n=>`<button type="button" class="szb" data-lz-faces="${n}" aria-pressed="${LZ.faces===n}"${LZ.shape==='curva'&&n!==1?' disabled':''}><b>${lzCaras(n)}</b><span>${LZ.shape==='curva'?'Con base LED':'Caja de '+(n===4?({P:10,M:13,L:15}[LZ.size]):9)+' cm de fondo'}</span></button>`).join('')}</div>
    </div></fieldset>
    <fieldset class="lz-step" data-step="2">${lzHead(2,'Fotos de tus caras')}<div class="lz-sb">
      <div class="lz-faces">${faces}</div>
      <div class="lz-acts" style="margin-top:10px"><button type="button" class="lz-mini" data-lz-same${any?'':' disabled'}>Usar la misma foto en todas las caras</button></div>
      <p class="hint" style="margin:8px 0 0">Tus fotos y el encuadre de cada cara se envían junto con tu pedido: no tenés que mandarnos nada más. Mientras no subas una, ves un ejemplo.</p>
      <div class="lz-adj"><p class="hint" id="lzEditing" style="margin:0 0 6px"></p>
        <label class="hint lz-zoom">Zoom <input type="range" id="lzZoom" min="1" max="4" step="0.02" value="${f0.zoom}"${f0.img?'':' disabled'}></label>
        <button type="button" class="lz-mini" data-lz-center${f0.img?'':' disabled'}>Centrar</button></div>
    </div></fieldset>
    <fieldset class="lz-step" data-step="3">${lzHead(3,'Elegí el marco')}<div class="lz-sb">
      ${LZ.faces===4?'<p class="hint" style="margin:0 0 8px">4 caras solo está disponible en el rectángulo vertical de 10 x 15 cm.</p>':''}
      <div class="lz-opts" role="group" aria-label="Marco">${LITHO.shapes.map(x=>`<button type="button" class="szb" data-lz-shape="${esc(x.id)}" aria-pressed="${x.id===s.id}"${LZ.faces===4&&x.id!=='rect'?' disabled':''}><b>${esc(x.name)}</b></button>`).join('')}</div>
      ${s.orient?`<div class="lz-opts" role="group" aria-label="Orientación" style="margin-top:8px"><button type="button" class="szb" data-lz-orient="v" aria-pressed="${LZ.orient==='v'}"><b>Vertical</b></button><button type="button" class="szb" data-lz-orient="h" aria-pressed="${LZ.orient==='h'}"${LZ.faces===4?' disabled':''}><b>Horizontal</b></button></div>`:''}
      ${s.id==='tematico'?`<label class="lb" for="lzTheme" style="margin-top:8px;display:block">¿Qué tema querés para el marco?</label><input type="text" id="lzTheme" maxlength="80" value="${esc(LZ.theme)}" placeholder="Ej.: dinosaurios, flores, fútbol">`:''}
    </div></fieldset>
    <fieldset class="lz-step" data-step="4">${lzHead(4,'Elegí el tamaño')}<div class="lz-sb">
      <div class="lz-opts" role="group" aria-label="Tamaño">${s.sizes.map(z=>`<button type="button" class="szb" data-lz-size="${esc(z.key)}" aria-pressed="${z.key===LZ.size}"${LZ.faces===4&&z.key!=='P'?' disabled':''}><b>${esc(z.label)}</b><em class="num">${fmt(s.prices[z.key][lzIdx()])}</em></button>`).join('')}</div>
    </div></fieldset>
  </div>
  <div class="lz-side">
    <p class="hint lz-cap"><b>Acomodá tus fotos:</b> tocá una cara y arrastrá la foto dentro del marco (zoom con rueda o pellizco).</p>
    <div class="lz-stage"><canvas id="lzCanvas" width="720" height="340" aria-label="Vista de frente de tus litofanías: arrastrá para acomodar la foto"></canvas></div>
    <p class="hint lz-cap"><b>Tu lámpara en 3D:</b> arrastrala para girarla. Vista aproximada: el resultado real depende de tu foto.</p>
    <div class="lz-stage"><canvas id="lz3d" width="720" height="400" aria-label="Vista 3D de tu lámpara con litofanías: arrastrá para girarla"></canvas></div>
    <div class="lz-row"><label class="lz-light"><input type="checkbox" id="lzLight" ${LZ.light?'checked':''}> Luz encendida</label>
      <label class="lz-light"><input type="checkbox" id="lzAuto" ${LZ.auto?'checked':''}> Giro automático</label></div>
    <div class="warn" id="lzMsg" role="alert" hidden></div>
    <div class="lz-total" id="lzTotal"></div>
  </div></div>`;
  lzSteps(); lzSyncUI(); lzDraw(); lz3dStart(); lzQuote();
}
/* Texto y control de zoom de la cara que se está acomodando (sin volver a armar el formulario). */
function lzSyncUI(){
  const f=LZ.fd[LZ.active], ed=qs('#lzEditing'); if(!ed) return;
  ed.innerHTML=f.img?`Acomodando: <b>${esc(lzFaceName(LZ.active))}</b>`:`<b>${esc(lzFaceName(LZ.active))}</b>: subí una foto para poder acomodarla.`;
  const z=qs('#lzZoom'); if(z){z.value=f.zoom; z.disabled=!f.img;}
  const c=qs('[data-lz-center]'); if(c) c.disabled=!f.img;
  document.querySelectorAll('[data-lz-pick]').forEach(b=>b.setAttribute('aria-pressed',Number(b.dataset.lzPick)===LZ.active));
}
/* ---- vista previa de frente ---- */
function lzPath(c,id,x,y,w,h){
  c.beginPath();
  const gg=(id===LZ.shape&&id!=='tematico'&&LZ_POLY[id])?lzGeo(LZ.shape,LZ.size,LZ.orient):null;
  if(gg){   /* ventana real del kit, ajustada al rectángulo (x,y,w,h) de la foto */
    const wx=gg.w.map(q=>q[0]), wy=gg.w.map(q=>q[1]), x0=Math.min(...wx), y1=Math.max(...wy);
    gg.w.forEach((q,i)=>{const X=x+(q[0]-x0)/gg.ww*w, Y=y+(y1-q[1])/gg.wh*h; i?c.lineTo(X,Y):c.moveTo(X,Y);}); c.closePath(); return;
  }
  const r=Math.min(w,h)*0.06;
  if(id==='ovalo'||id==='circulo'){c.ellipse(x+w/2,y+h/2,w/2,h/2,0,0,Math.PI*2);}
  else if(id==='corazon'){
    const cx=x+w/2, t=y+h*0.30;
    c.moveTo(cx,y+h);
    c.bezierCurveTo(x-w*0.15,y+h*0.62,x+w*0.02,y,cx,t);
    c.bezierCurveTo(x+w*0.98,y,x+w*1.15,y+h*0.62,cx,y+h);
  }
  else if(id==='arco'){const rr=w/2; c.moveTo(x,y+h); c.lineTo(x,y+rr); c.arc(x+rr,y+rr,rr,Math.PI,0); c.lineTo(x+w,y+h); c.closePath();}
  else if(id==='hexagono'){const k=0.25; c.moveTo(x+w*k,y); c.lineTo(x+w*(1-k),y); c.lineTo(x+w,y+h/2); c.lineTo(x+w*(1-k),y+h); c.lineTo(x+w*k,y+h); c.lineTo(x,y+h/2); c.closePath();}
  else {c.moveTo(x+r,y); c.arcTo(x+w,y,x+w,y+h,r); c.arcTo(x+w,y+h,x,y+h,r); c.arcTo(x,y+h,x,y,r); c.arcTo(x,y,x+w,y,r); c.closePath();}
}
function lzSample(){ /* foto de ejemplo cuando la cara todavía no tiene la suya */
  const c=document.createElement('canvas'); c.width=480; c.height=480; const g=c.getContext('2d');
  const sky=g.createLinearGradient(0,0,0,480); sky.addColorStop(0,'#2b2f6b'); sky.addColorStop(.55,'#d9806b'); sky.addColorStop(1,'#f3d49a'); g.fillStyle=sky; g.fillRect(0,0,480,480);
  g.fillStyle='#fff3c4'; g.beginPath(); g.arc(330,190,60,0,7); g.fill();
  g.fillStyle='#3a2c4f'; g.beginPath(); g.moveTo(0,480); g.lineTo(0,330); g.lineTo(120,250); g.lineTo(220,350); g.lineTo(330,270); g.lineTo(480,380); g.lineTo(480,480); g.fill();
  g.fillStyle='#1d1530'; g.beginPath(); g.moveTo(0,480); g.lineTo(0,410); g.lineTo(160,370); g.lineTo(300,420); g.lineTo(480,390); g.lineTo(480,480); g.fill();
  return c;
}
let lzSampleImg=null;
/* Cuánto sobra la foto (en px) a cada lado del marco con su zoom actual: es el recorrido del arrastre. */
function lzOver(pw,ph,f){
  if(!f.img) return [0,0];
  const b=Math.max(pw/f.img.width,ph/f.img.height)*f.zoom;
  return [Math.max(0,(f.img.width*b-pw)/2),Math.max(0,(f.img.height*b-ph)/2)];
}
/* Foto -> tono de litofanía (luz encendida: cálida y brillante; apagada: blanco con relieve) a la medida de un panel.
   La foto siempre cubre todo el marco (escala "cover" y posición acotada): no quedan huecos. */
function lzTone(pw,ph,f){
  const src=f.img||(lzSampleImg||(lzSampleImg=lzSample()));
  const c=document.createElement('canvas'); c.width=Math.max(1,pw); c.height=Math.max(1,ph); const g=c.getContext('2d',{willReadFrequently:true});
  const zoom=LZ_CLAMP(f.zoom,1,4), iw=src.width, ih=src.height, base=Math.max(pw/iw,ph/ih)*zoom, dw=iw*base, dh=ih*base;
  const mx=Math.max(0,(dw-pw)/2), my=Math.max(0,(dh-ph)/2);
  const ox=LZ_CLAMP(f.ox,-1,1), oy=LZ_CLAMP(f.oy,-1,1);
  g.fillStyle='#000'; g.fillRect(0,0,pw,ph);
  g.drawImage(src,(pw-dw)/2+ox*mx,(ph-dh)/2+oy*my,dw,dh);
  const d=g.getImageData(0,0,c.width,c.height), a=d.data;
  for(let i=0;i<a.length;i+=4){
    let l=(a[i]*0.299+a[i+1]*0.587+a[i+2]*0.114)/255;
    l=Math.min(1,Math.max(0,(l-0.5)*1.25+0.52));   // contraste
    if(LZ.light){const v=Math.pow(l,0.85); a[i]=Math.min(255,255*v*1.02+8); a[i+1]=Math.min(255,236*v+6); a[i+2]=Math.min(255,185*v);}
    else{const v=238-(1-l)*70; a[i]=v; a[i+1]=v-3; a[i+2]=v-10;}
  }
  g.putImageData(d,0,0);
  return c;
}
function lzDraw(){
  const cv=qs('#lzCanvas'); if(!cv||!LITHO.shapes) return;
  const g=cv.getContext('2d'), W=cv.width, H=cv.height, n=LZ.faces, s=lzShape();
  const bg=g.createRadialGradient(W/2,H/2,40,W/2,H/2,W*0.7);
  if(LZ.light){bg.addColorStop(0,'#2a2046'); bg.addColorStop(1,'#0d0a1c');} else {bg.addColorStop(0,'#cfc9dd'); bg.addColorStop(1,'#a9a2c0');}
  g.fillStyle=bg; g.fillRect(0,0,W,H);
  const dims=[...Array(n)].map((_,i)=>lzFaceDims(i));
  const gap=n>2?12:24, pad=28, lab=28, availW=W-pad*2-gap*(n-1), availH=H-pad*2-lab;
  const sumW=dims.reduce((a,d)=>a+d[0]+2.4,0), maxH=Math.max(...dims.map(d=>d[1]+2.4));
  const k=Math.min(availW/sumW,availH/maxH);
  let x=pad+(availW-sumW*k)/2+1.2*k; LZ.rect=[];
  for(let i=0;i<n;i++){
    const pw=Math.max(8,Math.round(dims[i][0]*k)), ph=Math.max(8,Math.round(dims[i][1]*k)), y=pad+(availH-ph)/2, f=LZ.fd[i];
    LZ.rect.push({x,y,pw,ph});
    const tone=lzTone(pw,ph,f);
    if(s.id!=='curva'){   /* caja con la silueta real del marco */
      const kk=pw/(dims[i][0]*10), bx=lzFaceGeo(i).o;
      g.save(); g.beginPath(); bx.forEach((q,j)=>{const X=x+pw/2+q[0]*kk, Y=y+ph/2-q[1]*kk; j?g.lineTo(X,Y):g.moveTo(X,Y);}); g.closePath();
      if(LZ.light){g.shadowColor='rgba(255,205,120,.35)'; g.shadowBlur=30;}
      g.fillStyle='#121016'; g.fill(); g.shadowBlur=0; g.lineWidth=2; g.strokeStyle='#5f5a72'; g.lineJoin='round'; g.stroke(); g.restore();
    }
    g.save();
    if(LZ.light){g.shadowColor='rgba(255,205,120,.85)'; g.shadowBlur=40; g.fillStyle='#ffd88a'; lzPath(g,s.id,x,y,pw,ph); g.fill();}
    else{g.shadowColor='rgba(40,30,70,.35)'; g.shadowBlur=16; g.shadowOffsetY=8; g.fillStyle='#e9e5ee'; lzPath(g,s.id,x,y,pw,ph); g.fill();}
    g.restore(); g.save();
    lzPath(g,s.id,x,y,pw,ph); g.clip(); g.drawImage(tone,x,y);
    if(s.id==='curva'){const sh=g.createLinearGradient(x,0,x+pw,0); sh.addColorStop(0,'rgba(0,0,0,.35)'); sh.addColorStop(.25,'rgba(0,0,0,0)'); sh.addColorStop(.75,'rgba(0,0,0,0)'); sh.addColorStop(1,'rgba(0,0,0,.35)'); g.fillStyle=sh; g.fillRect(x,y,pw,ph);}
    g.restore();
    g.save(); if(s.id==='curva'){lzPath(g,s.id,x,y,pw,ph); g.lineWidth=14; g.strokeStyle='#4a4558'; g.stroke(); g.lineWidth=11; g.strokeStyle='#0b0a0e'; g.stroke();} else {lzPath(g,s.id,x,y,pw,ph); g.lineWidth=2; g.strokeStyle='#000'; g.stroke();} if(s.id==='tematico'){lzPath(g,s.id,x,y,pw,ph); g.lineWidth=4; g.strokeStyle='#7a5cf0'; g.stroke();}
    if(s.id==='tematico'){lzPath(g,s.id,x+9,y+9,pw-18,ph-18); g.lineWidth=2; g.strokeStyle='#ffd88a'; g.stroke();}
    g.restore();
    if(i===LZ.active){g.save(); g.setLineDash([7,5]); g.lineWidth=3; g.strokeStyle='#2fd0e6'; if(s.id==='curva'||!LZ_POLY[s.id]) g.strokeRect(x-4,y-4,pw+8,ph+8); else {g.lineWidth=2.5; lzPath(g,s.id,x,y,pw,ph); g.stroke();} g.restore();}
    g.fillStyle=i===LZ.active?'#2fd0e6':(LZ.light?'rgba(255,236,200,.85)':'rgba(40,30,70,.75)'); g.font='700 14px system-ui,sans-serif'; g.textAlign='center';
    g.fillText(`${i+1} · ${LZ_NAMES[n][i]}${f.img?'':' (ejemplo)'}`,x+pw/2,H-pad+8);
    x+=pw+2.4*k+gap;
  }
  LZ3.dirty=true; LZ3.need=true;
}
/* ---- vista 3D: caja con las litofanías en sus caras, girable ---- */
const LZ3={dirty:true,need:true,raf:0,drag:null};
function lz3dTextures(){
  const n=LZ.faces, s=lzShape(), S=22; /* px por cm */
  LZ3.tex=[];
  for(let i=0;i<n;i++){
    const [fw,fh]=lzFaceDims(i), fg=lzFaceGeo(i), ob=fg?fg.ob:[-fw*5,-fh*5,fw*5,fh*5], sp=S/10;   /* textura = caja completa; la foto va en la ventana */
    const tw=Math.round((ob[2]-ob[0])*sp), th=Math.round((ob[3]-ob[1])*sp), mx=Math.round((-fw*5-ob[0])*sp), my=Math.round((ob[3]-fh*5)*sp), ww=Math.round(fw*S), wh=Math.round(fh*S);
    const c=document.createElement('canvas'); c.width=tw; c.height=th; const g=c.getContext('2d');
    g.fillStyle='#121016'; g.fillRect(0,0,tw,th);
    const tone=lzTone(ww,wh,LZ.fd[i]);
    if(LZ.light){g.save(); g.shadowColor='rgba(255,205,120,.9)'; g.shadowBlur=14; g.fillStyle='#ffd88a'; lzPath(g,s.id,mx,my,ww,wh); g.fill(); g.restore();}
    g.save(); lzPath(g,s.id,mx,my,ww,wh); g.clip(); g.drawImage(tone,mx,my); g.restore();
    g.lineWidth=3; g.strokeStyle=s.id==='tematico'?'#7a5cf0':'#000'; lzPath(g,s.id,mx,my,ww,wh); g.stroke();
    LZ3.tex.push(c);
  }
}
function lz3dTri(g,img,p0,p1,p2,t0,t1,t2){
  const cx=(p0[0]+p1[0]+p2[0])/3, cy=(p0[1]+p1[1]+p2[1])/3, e=0.7;
  const ex=p=>{const dx=p[0]-cx, dy=p[1]-cy, l=Math.hypot(dx,dy)||1; return [p[0]+dx/l*e,p[1]+dy/l*e];};
  const q0=ex(p0), q1=ex(p1), q2=ex(p2);
  const det=(t1[0]-t0[0])*(t2[1]-t0[1])-(t2[0]-t0[0])*(t1[1]-t0[1]); if(Math.abs(det)<1e-9) return;
  const a=((p1[0]-p0[0])*(t2[1]-t0[1])-(p2[0]-p0[0])*(t1[1]-t0[1]))/det, c=((p2[0]-p0[0])*(t1[0]-t0[0])-(p1[0]-p0[0])*(t2[0]-t0[0]))/det;
  const b=((p1[1]-p0[1])*(t2[1]-t0[1])-(p2[1]-p0[1])*(t1[1]-t0[1]))/det, d=((p2[1]-p0[1])*(t1[0]-t0[0])-(p1[1]-p0[1])*(t2[0]-t0[0]))/det;
  g.save(); g.beginPath(); g.moveTo(q0[0],q0[1]); g.lineTo(q1[0],q1[1]); g.lineTo(q2[0],q2[1]); g.closePath(); g.clip();
  g.transform(a,b,c,d,p0[0]-a*t0[0]-c*t0[1],p0[1]-b*t0[0]-d*t0[1]); g.drawImage(img,0,0); g.restore();
}
/* Escena común: fondo, resplandor, sombra en el piso y proyección girable. */
function lz3dScene(cv,bw,bh,bd){
  const g=cv.getContext('2d'), W=cv.width, H=cv.height;
  const bg=g.createRadialGradient(W/2,H/2,30,W/2,H/2,W*0.65);
  if(LZ.light){bg.addColorStop(0,'#5b4a92'); bg.addColorStop(1,'#1d1638');} else {bg.addColorStop(0,'#e4dff0'); bg.addColorStop(1,'#b9b2cf');}
  g.fillStyle=bg; g.fillRect(0,0,W,H);
  const R=Math.hypot(bw,bh,bd)/2, dist=R*3.6, F=H*0.4*dist/R;
  const cy=Math.cos(LZ.yaw), sy=Math.sin(LZ.yaw), cp=Math.cos(LZ.pitch), sp=Math.sin(LZ.pitch);
  const rot=p=>{const x1=p[0]*cy+p[2]*sy, z1=-p[0]*sy+p[2]*cy; return [x1,p[1]*cp-z1*sp,p[1]*sp+z1*cp];};
  const proj=p=>{const r=rot(p), d=dist-r[2]; return [W/2+F*r[0]/d, H*0.52-F*r[1]/d, r[2]];};
  if(LZ.light){const c=proj([0,0,0]), gl=g.createRadialGradient(c[0],c[1],10,c[0],c[1],H*0.5); gl.addColorStop(0,'rgba(255,200,110,.38)'); gl.addColorStop(1,'rgba(255,200,110,0)'); g.fillStyle=gl; g.fillRect(0,0,W,H);}
  const fl=proj([0,-bh/2-0.2,0]), rr=F*Math.hypot(bw,bd)/2/dist;
  g.save(); g.fillStyle=LZ.light?'rgba(0,0,0,.55)':'rgba(40,30,70,.3)'; g.beginPath(); g.ellipse(fl[0],fl[1]+6,rr*1.05,rr*0.28,0,0,Math.PI*2); g.fill(); g.restore();
  return {g,W,H,proj,rot};
}
/* Cara plana con textura (rejilla de triángulos para la perspectiva); clip = contorno ya proyectado. */
function lz3dTexFace(g,proj,P3,tex,clip){
  const N=10, tw=tex.width, th=tex.height;
  const pt=(u,v)=>{const lerp=(a,b,t)=>[a[0]+(b[0]-a[0])*t,a[1]+(b[1]-a[1])*t,a[2]+(b[2]-a[2])*t];
    return proj(lerp(lerp(P3[0],P3[1],u),lerp(P3[3],P3[2],u),v));};
  const grid=[]; for(let j=0;j<=N;j++){const row=[]; for(let i=0;i<=N;i++) row.push(pt(i/N,j/N)); grid.push(row);}
  g.save();
  if(clip){g.beginPath(); clip.forEach((q,i)=>i?g.lineTo(q[0],q[1]):g.moveTo(q[0],q[1])); g.closePath(); g.clip();}
  for(let j=0;j<N;j++) for(let i=0;i<N;i++){
    const a=grid[j][i], b=grid[j][i+1], c=grid[j+1][i+1], d=grid[j+1][i];
    const ta=[i/N*tw,j/N*th], tb=[(i+1)/N*tw,j/N*th], tc=[(i+1)/N*tw,(j+1)/N*th], td=[i/N*tw,(j+1)/N*th];
    lz3dTri(g,tex,a,b,c,ta,tb,tc); lz3dTri(g,tex,a,c,d,ta,tc,td);
  }
  g.restore();
}
const lz3dWall=v=>{const c=Math.round(26+40*v); return `rgb(${c},${c-1},${c+10})`;};
/* Cajas de 1 o 2 caras: el contorno real del marco extruido 9 cm de fondo (corazón, óvalo, círculo, arco, hexágono, rectángulos). */
function lz3dShaped(cv){
  const [pw,ph]=lzDims(); let out=lzFaceGeo(0).o.map(q=>[q[0]/10,q[1]/10]);
  let ar=0; out.forEach((q,i)=>{const r=out[(i+1)%out.length]; ar+=q[0]*r[1]-r[0]*q[1];}); if(ar<0) out=out.slice().reverse();   /* antihorario */
  const bx0=Math.min(...out.map(q=>q[0])), bx1=Math.max(...out.map(q=>q[0])), by0=Math.min(...out.map(q=>q[1])), by1=Math.max(...out.map(q=>q[1]));
  out=out.map(q=>[q[0]-(bx0+bx1)/2,q[1]-(by0+by1)/2]);   /* la caja queda centrada en la escena */
  const bw=bx1-bx0, bh=by1-by0, bd=9.3, hw=bw/2, hh=bh/2, hd=bd/2;
  const {g,proj,rot}=lz3dScene(cv,bw,bh,bd), n=LZ.faces, T=i=>LZ3.tex&&LZ3.tex[i]||null;
  const items=[];
  for(let i=0;i<out.length;i++){   /* paredes laterales */
    const a=out[i], b=out[(i+1)%out.length], dx=b[0]-a[0], dy=b[1]-a[1], L=Math.hypot(dx,dy)||1;
    const nr=rot([dy/L,-dx/L,0]); if(nr[2]<=0) continue;
    const q=[[a[0],a[1],hd],[b[0],b[1],hd],[b[0],b[1],-hd],[a[0],a[1],-hd]].map(proj);
    items.push({z:(q[0][2]+q[1][2]+q[2][2]+q[3][2])/4,draw(){
      g.beginPath(); q.forEach((p,k)=>k?g.lineTo(p[0],p[1]):g.moveTo(p[0],p[1])); g.closePath();
      const v=Math.max(0,nr[0]*-0.45+nr[1]*0.55+nr[2]*0.7); g.fillStyle=g.strokeStyle=lz3dWall(v); g.lineWidth=0.8; g.fill(); g.stroke();}});
  }
  const ez=rot([0,0,1])[2];
  const flat=(sign,tex)=>{
    const z=sign*hd, pts=out.map(q=>proj([q[0],q[1],z])), c3=sign>0?[[-hw,hh,z],[hw,hh,z],[hw,-hh,z],[-hw,-hh,z]]:[[hw,hh,z],[-hw,hh,z],[-hw,-hh,z],[hw,-hh,z]];
    items.push({z:proj([0,0,z])[2],draw(){
      if(tex) lz3dTexFace(g,proj,c3,tex,pts);
      else{g.beginPath(); pts.forEach((p,k)=>k?g.lineTo(p[0],p[1]):g.moveTo(p[0],p[1])); g.closePath(); g.fillStyle='#15131a'; g.fill();}
      g.beginPath(); pts.forEach((p,k)=>k?g.lineTo(p[0],p[1]):g.moveTo(p[0],p[1])); g.closePath(); g.strokeStyle='#5f5a72'; g.lineWidth=1.5; g.lineJoin='round'; g.stroke();}});
  };
  if(ez>0) flat(1,T(0)); else if(ez<0) flat(-1,n===2?T(1):null);
  items.sort((a,b)=>a.z-b.z); items.forEach(it=>it.draw());
  g.fillStyle=LZ.light?'rgba(255,236,200,.8)':'rgba(40,30,70,.7)'; g.font='700 14px system-ui,sans-serif'; g.textAlign='center';
  g.fillText(`${lzCaras(n)} · ${lzShape().name} ${(lzShape().sizes.find(z=>z.key===LZ.size)||{}).label||''} · ${lzDepth()} cm de fondo`,cv.width/2,cv.height-12);
}
/* Placa curva: panel curvo (radio = ancho) de pie sobre su base con el LED. */
function lz3dCurva(cv){
  const [pw,ph]=lzDims(), Rr=pw, th0=pw/(2*Rr), N=28, hh=ph/2, sag=Rr*(1-Math.cos(th0)), baseH=1.6, baseD=4.2, baseW=Math.min(13,pw+3);
  const {g,proj,rot}=lz3dScene(cv,Math.max(pw,baseW),ph+baseH,Math.max(baseD,sag+1));
  const tex=LZ3.tex&&LZ3.tex[0], items=[], cz=sag/2;
  const arc=j=>{const t=-th0+2*th0*j/N; return [Rr*Math.sin(t),Rr*Math.cos(t)-Rr*Math.cos(th0)-cz+sag/2-sag/2, t];};
  const yb=-hh;
  for(let j=0;j<N;j++){
    const a=arc(j), b=arc(j+1), P=[[a[0],hh,a[1]],[b[0],hh,b[1]],[b[0],yb,b[1]],[a[0],yb,a[1]]], q=P.map(proj), tm=(a[2]+b[2])/2, nr=rot([Math.sin(tm),0,Math.cos(tm)]);
    items.push({z:(q[0][2]+q[1][2]+q[2][2]+q[3][2])/4,draw(){
      if(nr[2]>0&&tex){const tw=tex.width,thh=tex.height,u0=j/N*tw,u1=(j+1)/N*tw;
        lz3dTri(g,tex,q[0],q[1],q[2],[u0,0],[u1,0],[u1,thh]); lz3dTri(g,tex,q[0],q[2],q[3],[u0,0],[u1,thh],[u0,thh]);}
      else{g.beginPath(); q.forEach((p,k)=>k?g.lineTo(p[0],p[1]):g.moveTo(p[0],p[1])); g.closePath(); g.fillStyle=g.strokeStyle=nr[2]>0?'#15131a':'#0e0c12'; g.lineWidth=0.8; g.fill(); g.stroke();}}});
  }
  const bx0=-baseW/2,bx1=baseW/2,by0=yb-baseH,by1=yb,bz0=-baseD/2-sag/2+0.0,bz1=baseD/2-sag/2+0.0;
  const face=(c3,nrm,col)=>{const nr=rot(nrm); if(nr[2]<=0) return; const q=c3.map(proj);
    items.push({z:(q[0][2]+q[1][2]+q[2][2]+q[3][2])/4-0.01,draw(){g.beginPath(); q.forEach((p,k)=>k?g.lineTo(p[0],p[1]):g.moveTo(p[0],p[1])); g.closePath(); g.fillStyle=col; g.fill(); g.strokeStyle='#5f5a72'; g.lineWidth=1.2; g.stroke();}});};
  face([[bx0,by1,bz1],[bx1,by1,bz1],[bx1,by0,bz1],[bx0,by0,bz1]],[0,0,1],'#1c1923');
  face([[bx1,by1,bz0],[bx0,by1,bz0],[bx0,by0,bz0],[bx1,by0,bz0]],[0,0,-1],'#15131a');
  face([[bx1,by1,bz1],[bx1,by1,bz0],[bx1,by0,bz0],[bx1,by0,bz1]],[1,0,0],'#17141c');
  face([[bx0,by1,bz0],[bx0,by1,bz1],[bx0,by0,bz1],[bx0,by0,bz0]],[-1,0,0],'#17141c');
  face([[bx0,by1,bz0],[bx1,by1,bz0],[bx1,by1,bz1],[bx0,by1,bz1]],[0,1,0],'#2b2833');
  items.sort((a,b)=>a.z-b.z); items.forEach(it=>it.draw());
  g.fillStyle=LZ.light?'rgba(255,236,200,.8)':'rgba(40,30,70,.7)'; g.font='700 14px system-ui,sans-serif'; g.textAlign='center';
  g.fillText(`${lzCaras(LZ.faces)} · ${pw} × ${ph} cm · placa curva con base LED`,cv.width/2,cv.height-12);
}
function lz3dDraw(){
  const cv=qs('#lz3d'); if(!cv||!LITHO.shapes) return;
  if(LZ3.dirty||!LZ3.tex){lz3dTextures(); LZ3.dirty=false;}
  if(LZ.faces!==4){ return lzShape().id==='curva'?lz3dCurva(cv):lz3dShaped(cv); }
  const g=cv.getContext('2d'), W=cv.width, H=cv.height, n=LZ.faces;
  const bg=g.createRadialGradient(W/2,H/2,30,W/2,H/2,W*0.65);
  if(LZ.light){bg.addColorStop(0,'#5b4a92'); bg.addColorStop(1,'#1d1638');} else {bg.addColorStop(0,'#e4dff0'); bg.addColorStop(1,'#b9b2cf');}
  g.fillStyle=bg; g.fillRect(0,0,W,H);
  const [pw0,ph0]=lzDims(), bw=pw0+2.4, bh=ph0+2.4, bd=lzDepth()+2.4, hw=bw/2, hh=bh/2, hd=bd/2;
  const R=Math.hypot(bw,bh,bd)/2, dist=R*3.6, F=H*0.4*dist/R;
  const cy=Math.cos(LZ.yaw), sy=Math.sin(LZ.yaw), cp=Math.cos(LZ.pitch), sp=Math.sin(LZ.pitch);
  const proj=p=>{const x1=p[0]*cy+p[2]*sy, z1=-p[0]*sy+p[2]*cy, y2=p[1]*cp-z1*sp, z2=p[1]*sp+z1*cp, d=dist-z2; return [W/2+F*x1/d, H*0.52-F*y2/d, z2];};
  if(LZ.light){ /* resplandor de la luz alrededor de la caja */
    const c=proj([0,0,0]), gl=g.createRadialGradient(c[0],c[1],10,c[0],c[1],H*0.5); gl.addColorStop(0,'rgba(255,200,110,.38)'); gl.addColorStop(1,'rgba(255,200,110,0)'); g.fillStyle=gl; g.fillRect(0,0,W,H);
  }
  /* sombra en el piso */
  const fl=proj([0,-hh-0.2,0]); g.save(); g.fillStyle=LZ.light?'rgba(0,0,0,.55)':'rgba(40,30,70,.3)'; g.beginPath(); g.ellipse(fl[0],fl[1]+6,F*Math.hypot(bw,bd)/2/dist*1.05,F*Math.hypot(bw,bd)/2/dist*0.28,0,0,Math.PI*2); g.fill(); g.restore();
  /* caras: [TL,TR,BR,BL] vistas desde afuera; textura según cuántas caras haya */
  const T=i=>LZ3.tex&&LZ3.tex[i]||null;
  const faces=[
    {c:[[-hw,hh,hd],[hw,hh,hd],[hw,-hh,hd],[-hw,-hh,hd]],tex:T(0)},                                  // frente
    {c:[[hw,hh,-hd],[-hw,hh,-hd],[-hw,-hh,-hd],[hw,-hh,-hd]],tex:n===1?null:(n===2?T(1):T(2))},                   // atrás
    {c:[[hw,hh,hd],[hw,hh,-hd],[hw,-hh,-hd],[hw,-hh,hd]],tex:n===4?T(1):null},                       // derecha
    {c:[[-hw,hh,-hd],[-hw,hh,hd],[-hw,-hh,hd],[-hw,-hh,-hd]],tex:n===4?T(3):null},                   // izquierda
    {c:[[-hw,hh,-hd],[hw,hh,-hd],[hw,hh,hd],[-hw,hh,hd]],tex:null,top:true}                           // tapa
  ];
  const vis=[];
  for(const f of faces){
    const p=f.c.map(proj), area=(p[1][0]-p[0][0])*(p[2][1]-p[1][1])-(p[1][1]-p[0][1])*(p[2][0]-p[1][0]);
    if(area>0){f.p=p; f.z=(p[0][2]+p[1][2]+p[2][2]+p[3][2])/4; vis.push(f);}
  }
  vis.sort((a,b)=>a.z-b.z);
  const N=10;
  for(const f of vis){
    if(!f.tex){
      g.beginPath(); f.p.forEach((q,i)=>i?g.lineTo(q[0],q[1]):g.moveTo(q[0],q[1])); g.closePath();
      g.fillStyle=f.top?'#2b2833':'#15131a'; g.fill(); g.strokeStyle='#5f5a72'; g.lineWidth=1.5; g.stroke();
      continue;
    }
    const tw=f.tex.width, th=f.tex.height, P3=f.c;
    const pt=(u,v)=>{const top=[P3[0][0]+(P3[1][0]-P3[0][0])*u,P3[0][1]+(P3[1][1]-P3[0][1])*u,P3[0][2]+(P3[1][2]-P3[0][2])*u],
      bot=[P3[3][0]+(P3[2][0]-P3[3][0])*u,P3[3][1]+(P3[2][1]-P3[3][1])*u,P3[3][2]+(P3[2][2]-P3[3][2])*u];
      return proj([top[0]+(bot[0]-top[0])*v,top[1]+(bot[1]-top[1])*v,top[2]+(bot[2]-top[2])*v]);};
    const grid=[]; for(let j=0;j<=N;j++){const row=[]; for(let i=0;i<=N;i++) row.push(pt(i/N,j/N)); grid.push(row);}
    for(let j=0;j<N;j++) for(let i=0;i<N;i++){
      const a=grid[j][i], b=grid[j][i+1], c=grid[j+1][i+1], d=grid[j+1][i];
      const ta=[i/N*tw,j/N*th], tb=[(i+1)/N*tw,j/N*th], tc=[(i+1)/N*tw,(j+1)/N*th], td=[i/N*tw,(j+1)/N*th];
      lz3dTri(g,f.tex,a,b,c,ta,tb,tc); lz3dTri(g,f.tex,a,c,d,ta,tc,td);
    }
    g.beginPath(); f.p.forEach((q,i)=>i?g.lineTo(q[0],q[1]):g.moveTo(q[0],q[1])); g.closePath(); g.strokeStyle='#5f5a72'; g.lineWidth=1.5; g.stroke();
  }
  g.fillStyle=LZ.light?'rgba(255,236,200,.8)':'rgba(40,30,70,.7)'; g.font='700 14px system-ui,sans-serif'; g.textAlign='center';
  g.fillText(`${lzCaras(n)} · ${lzShape().name} ${(lzShape().sizes.find(z=>z.key===LZ.size)||{}).label||''} · ${lzDepth()} cm de fondo`,W/2,H-12);
}
function lz3dStart(){
  if(LZ3.raf) return;
  const step=()=>{
    if(!qs('#lz3d')){LZ3.raf=0; return;}
    if(LZ.auto&&!LZ3.drag){LZ.yaw+=0.009; LZ3.need=true;}
    if(LZ3.need&&!document.hidden){LZ3.need=false; try{lz3dDraw();}catch(err){console.error('vista 3D',err);}}
    LZ3.raf=requestAnimationFrame(step);
  };
  LZ3.raf=requestAnimationFrame(step);
}
/* ---- total (lo calcula el servidor) ---- */
let lzTimer=0, lzSeq=0;
function lzSummary(){
  const s=lzShape(), z=s.sizes.find(x=>x.key===LZ.size)||s.sizes[0];
  return `${lzCaras(LZ.faces)} · ${s.name} ${z.label}${s.orient?(LZ.orient==='h'?' · horizontal':' · vertical'):''}`;
}
/* Barra flotante fija abajo: el total siempre visible y vivo con cada cambio. */
function lzBarSize(){const b=qs('#lzTotal'), on=!!(b&&b.getClientRects().length&&getComputedStyle(b).position==='fixed'); document.body.style.setProperty('--lzbar',(on?b.offsetHeight:0)+'px'); document.body.classList.toggle('has-lzbar',on);}
window.addEventListener('hashchange',()=>setTimeout(lzBarSize,50)); window.addEventListener('resize',debounce(lzBarSize,120));
function lzQuote(){
  const box=qs('#lzTotal'); if(!box) return;
  const s=lzShape(), p=s.prices[LZ.size][lzIdx()];
  const qty=`<span class="step"><button type="button" data-lz-qty="-1" aria-label="Quitar uno">−</button><span class="num">${LZ.qty}</span><button type="button" data-lz-qty="1" aria-label="Agregar uno">+</button></span>`;
  box.innerHTML=`<div class="lzb-info"><span class="lzb-sum">${esc(lzSummary())}</span><span class="lzb-tot">Total <b class="num">${fmt(p*LZ.qty)}</b></span><span class="lzb-ship">Calculando envío…</span></div>${qty}<button class="add" type="button" data-lz-add>Agregar a mi pedido</button>`;
  lzBarSize();
  clearTimeout(lzTimer); const my=++lzSeq;
  lzTimer=setTimeout(async()=>{
    let q=null;
    try{q=await api('/quote',{method:'POST',body:JSON.stringify({items:[{code:LITHO.code,qty:LZ.qty,size:lzKey()}]})});}catch(e){}
    if(my!==lzSeq||!qs('#lzTotal')) return; LZ.quote=q;
    const b=qs('#lzTotal'); if(!b) return;
    if(!q){b.innerHTML='<div class="lzb-info"><span class="lzb-ship" style="color:#b00020">No pudimos calcular el precio ahora. Intentá de nuevo.</span></div>'; lzBarSize(); return;}
    const l=q.lines[0];
    b.innerHTML=`<div class="lzb-info"><span class="lzb-sum">${esc(lzSummary())}${LZ.qty>1?` · ${LZ.qty} × ${fmt(l.unit)}`:''}</span><span class="lzb-tot">Total a pagar <b class="num">${fmt(q.total)}</b></span><span class="lzb-ship">${q.free_shipping?'Envío gratis':'Incluye envío '+fmt(q.shipping_fee)} · hecha contra pedido</span></div>${qty}<button class="add" type="button" data-lz-add>Agregar a mi pedido</button>`;
    lzBarSize();
  },180);
}
function lzPhoto(file,idx){
  if(!file||!/^image\//.test(file.type)) return;
  const fr=new FileReader();
  fr.onload=()=>{const im=new Image(); im.onload=()=>{
    const k=Math.min(1,900/Math.max(im.width,im.height)), c=document.createElement('canvas'); c.width=Math.max(1,Math.round(im.width*k)); c.height=Math.max(1,Math.round(im.height*k));
    c.getContext('2d').drawImage(im,0,0,c.width,c.height);
    const t=document.createElement('canvas'), tk=Math.min(1,160/Math.max(c.width,c.height)); t.width=Math.max(1,Math.round(c.width*tk)); t.height=Math.max(1,Math.round(c.height*tk));
    t.getContext('2d').drawImage(c,0,0,t.width,t.height);
    /* "original" que viaja con el pedido: la foto completa (hasta 4000 px) ya derecha, en JPG, para que el recorte coincida */
    const ok=Math.min(1,4000/Math.max(im.width,im.height)), oc=document.createElement('canvas'); oc.width=Math.max(1,Math.round(im.width*ok)); oc.height=Math.max(1,Math.round(im.height*ok));
    const og=oc.getContext('2d'); og.fillStyle='#fff'; og.fillRect(0,0,oc.width,oc.height); og.drawImage(im,0,0,oc.width,oc.height);
    oc.toBlob(b=>{
      if(!b){lzMsg('No pudimos leer esa foto. Probá con otra (JPG o PNG).'); return;}
      LZ.fd[idx]={img:c,thumb:t.toDataURL('image/jpeg',0.7),orig:b,ow:oc.width,oh:oc.height,zoom:1,ox:0,oy:0}; LZ.active=idx; renderLito();
    },'image/jpeg',0.93);
  }; im.onerror=()=>lzMsg('No pudimos leer esa foto. Probá con otra (JPG o PNG).'); im.src=fr.result;};
  fr.readAsDataURL(file);
}
function lzMsg(m){const e=qs('#lzMsg'); if(!e) return; e.textContent=m||''; e.hidden=!m; if(m) e.scrollIntoView({block:'nearest'});}
/* Agregar a mi pedido: guarda TODA la configuración (caras, marco, tema, tamaño, orientación y, por cara, foto original, zoom y posición). */
async function lzAddToCart(){
  lzMsg('');
  const miss=[...Array(LZ.faces)].map((_,i)=>i).filter(i=>!LZ.fd[i].orig);
  if(miss.length){ lzMsg('Falta la foto de: '+miss.map(lzFaceName).join(', ')+'. Subí una foto en cada cara para poder pedir tu litofanía.'); LZ.active=miss[0]; lzSyncUI(); lzDraw(); return; }
  const s=lzShape(), id=rid();
  const label=`${lzCaras(LZ.faces)} · ${s.name} ${(s.sizes.find(z=>z.key===LZ.size)||{}).label||''}${s.orient?(LZ.orient==='h'?' · horizontal':' · vertical'):''}${LZ.shape==='tematico'&&LZ.theme.trim()?' · tema: '+LZ.theme.trim().slice(0,80):''}`;
  const d={id,shape:LZ.shape,size:LZ.size,faces:LZ.faces,orient:s.orient?LZ.orient:'',theme:LZ.shape==='tematico'?LZ.theme.trim().slice(0,80):'',label,thumb:LZ.fd[0].thumb,created:Date.now(),
    fd:[...Array(LZ.faces)].map((_,i)=>({orig:LZ.fd[i].orig,ow:LZ.fd[i].ow,oh:LZ.fd[i].oh,zoom:LZ.fd[i].zoom,ox:LZ.fd[i].ox,oy:LZ.fd[i].oy}))};
  try{ await idb.put(d); }catch(e){ lzMsg('Tu navegador no nos dejó guardar las fotos (¿navegación privada o sin espacio?). Probá en una ventana normal.'); return; }
  DES[id]={thumb:d.thumb,label};
  const k=LITHO.code+'|'+lzKey()+'|'+id; setQty(k,LZ.qty); cartOpen(true);
}
const lzCopy=(from,to)=>{LZ.fd[to]=Object.assign({},LZ.fd[from]);};  /* misma foto (se comparte), encuadre propio de cada cara */
(function lzEvents(){
  const root=()=>qs('#litoForm');
  document.addEventListener('click',e=>{
    const b=e.target.closest('button'); if(!b||!root()||!root().contains(b)) return;
    const d=b.dataset;
    if(d.lzStep){LZ.step=Number(d.lzStep); lzSteps();}
    else if(d.lzShape){LZ.shape=d.lzShape; if(LZ.shape==='curva') LZ.faces=1; renderLito();}
    else if(d.lzOrient){LZ.orient=d.lzOrient; renderLito();}
    else if(d.lzFaces){LZ.faces=Number(d.lzFaces); if(LZ.faces===4&&!lzOk4(LZ.shape,LZ.size,LZ.orient)){LZ.shape='rect'; LZ.size='P'; LZ.orient='v';} renderLito();}
    else if(d.lzSize){LZ.size=d.lzSize; renderLito();}
    else if(d.lzQty){LZ.qty=Math.max(1,Math.min(20,LZ.qty+Number(d.lzQty))); lzQuote();}
    else if(d.lzPick!==undefined){LZ.active=Number(d.lzPick); lzSyncUI(); lzDraw();}
    else if(d.lzDel!==undefined){LZ.fd[Number(d.lzDel)]=lzNewFace(); renderLito();}
    else if('lzSame' in d){const src=lzHas(LZ.active)?LZ.active:LZ.fd.findIndex(f=>f.img); if(src>=0){for(let i=0;i<4;i++) if(i!==src) lzCopy(src,i); renderLito();}}
    else if('lzCenter' in d){const f=LZ.fd[LZ.active]; f.ox=0; f.oy=0; f.zoom=1; lzSyncUI(); lzDraw();}
    else if('lzAdd' in d){lzAddToCart();}
  });
  document.addEventListener('change',e=>{
    const t=e.target; if(!root()||!root().contains(t)) return;
    if(t.dataset.lzFile!==undefined) lzPhoto(t.files[0],Number(t.dataset.lzFile));
    else if(t.dataset.lzCopy!==undefined){ if(t.value!==''){lzCopy(Number(t.value),Number(t.dataset.lzCopy)); LZ.active=Number(t.dataset.lzCopy); renderLito();} }
    else if(t.id==='lzLight'){LZ.light=t.checked; lzDraw();}
    else if(t.id==='lzAuto'){LZ.auto=t.checked; LZ3.need=true;}
  });
  document.addEventListener('input',e=>{ if(e.target.id==='lzTheme'){ LZ.theme=e.target.value.slice(0,80); lzSteps(); } if(e.target.id==='lzZoom'){LZ.fd[LZ.active].zoom=LZ_CLAMP(Number(e.target.value),1,4); lzDraw();} });
  /* arrastre de la foto dentro del marco (ratón y táctil), pellizco para zoom */
  const ptrs=new Map(); let drag=null, pinch=null;
  const toCanvas=(cv,e)=>{const r=cv.getBoundingClientRect(), sc=cv.width/r.width; return [(e.clientX-r.left)*sc,(e.clientY-r.top)*sc,sc];};
  const faceAt=(x,y)=>LZ.rect.findIndex(r=>x>=r.x-8&&x<=r.x+r.pw+8&&y>=r.y-8&&y<=r.y+r.ph+8);
  document.addEventListener('pointerdown',e=>{
    const t=e.target.closest&&e.target.closest('#lzCanvas,#lz3d'); if(!t) return;
    if(t.id==='lz3d'){ LZ3.drag={x:e.clientX,y:e.clientY,yaw:LZ.yaw,pitch:LZ.pitch}; t.setPointerCapture&&t.setPointerCapture(e.pointerId); return; }
    const [x,y]=toCanvas(t,e); ptrs.set(e.pointerId,{x:e.clientX,y:e.clientY});
    t.setPointerCapture&&t.setPointerCapture(e.pointerId);
    if(ptrs.size===2){ const [a,b]=[...ptrs.values()]; pinch={d:Math.hypot(a.x-b.x,a.y-b.y)||1,z:LZ.fd[LZ.active].zoom}; drag=null; return; }
    const i=faceAt(x,y); if(i>=0&&i!==LZ.active){LZ.active=i; lzSyncUI(); lzDraw();}
    const f=LZ.fd[LZ.active];
    drag={cx:x,cy:y,ox:f.ox,oy:f.oy,face:LZ.active}; t.style.cursor='grabbing';
  });
  document.addEventListener('pointermove',e=>{
    if(LZ3.drag){ LZ.yaw=LZ3.drag.yaw+(e.clientX-LZ3.drag.x)*0.01; LZ.pitch=LZ_CLAMP(LZ3.drag.pitch+(e.clientY-LZ3.drag.y)*0.008,-0.05,1.0); LZ3.need=true; return; }
    const cv=qs('#lzCanvas'); if(!cv||!ptrs.has(e.pointerId)) return;
    ptrs.set(e.pointerId,{x:e.clientX,y:e.clientY});
    const f=LZ.fd[LZ.active];
    if(pinch&&ptrs.size>=2){ const [a,b]=[...ptrs.values()]; f.zoom=LZ_CLAMP(pinch.z*Math.hypot(a.x-b.x,a.y-b.y)/pinch.d,1,4); lzSyncUI(); lzDraw(); return; }
    if(!drag||!f.img||drag.face!==LZ.active) return;
    const r=LZ.rect[drag.face]; if(!r) return;
    const [x,y]=toCanvas(cv,e), [mx,my]=lzOver(r.pw,r.ph,f);
    /* la foto acompaña al dedo; no puede salirse del marco (siempre lo cubre) */
    f.ox=mx>0?LZ_CLAMP(drag.ox+(x-drag.cx)/mx,-1,1):0; f.oy=my>0?LZ_CLAMP(drag.oy+(y-drag.cy)/my,-1,1):0; lzDraw();
  });
  const up=e=>{
    LZ3.drag=null; ptrs.delete(e.pointerId); if(ptrs.size<2) pinch=null; if(!ptrs.size){drag=null; const cv=qs('#lzCanvas'); if(cv) cv.style.cursor='';}
    else drag=null;
  };
  document.addEventListener('pointerup',up); document.addEventListener('pointercancel',up);
  /* rueda del ratón: zoom de la cara bajo el cursor */
  document.addEventListener('wheel',e=>{
    const t=e.target.closest&&e.target.closest('#lzCanvas'); if(!t) return;
    const [x,y]=toCanvas(t,e), i=faceAt(x,y), idx=i>=0?i:LZ.active;
    if(!lzHas(idx)) return;
    e.preventDefault();
    if(idx!==LZ.active){LZ.active=idx; lzSyncUI();}
    const f=LZ.fd[idx]; f.zoom=LZ_CLAMP(f.zoom*Math.exp(-e.deltaY*0.0015),1,4); lzSyncUI(); lzDraw();
  },{passive:false});
})();

/* ---------- sides: modelos en los márgenes laterales (pantallas anchas) ---------- */
function initSides(){
  const wide=window.matchMedia('(min-width:1500px)');
  const PER=3; let DWELL=30; // segundos que espera cada modelo (se configura en el Syncer, por defecto 30)
  // La categoría de los sides se elige en el Syncer (sides_mode / sides_category en /settings): "any" o el slug de una categoría.
  const cfg=()=>SET.sides_mode==='category'&&SET.sides_category&&CATS.some(c=>c.slug===SET.sides_category)?SET.sides_category:'any';
  const mk=(cls,head)=>{const d=document.createElement('aside');d.className='side '+cls;d.setAttribute('aria-label','Modelos en tendencia');d.innerHTML=head+'<div class="sd"></div>';document.body.appendChild(d);return d;};
  const L=mk('l','<h2>Modelos en tendencia</h2>');
  const R=mk('r','<h2>Modelos en tendencia</h2>');
  const card=p=>`<button class="sc" type="button" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p,240,'loading="lazy" width="240" height="240"')}<span><b>${esc(p.name)}</b><em class="num">${sized(p)?'desde ':''}${fmt(p.price)}</em></span></button>`;
  // Cada tarjeta (slot) cambia por su cuenta en un momento aleatorio (40-80 s), con fundido, sin repetir modelos visibles.
  const slots=[];
  [L,R].forEach(side=>{const sd=side.querySelector('.sd');for(let k=0;k<PER;k++){const e=document.createElement('div');e.className='slot off';sd.appendChild(e);slots.push({el:e,code:'',timer:0});}});
  const reduce=()=>window.matchMedia('(prefers-reduced-motion:reduce)').matches;
  let pool=[], poolKey='', loadingPool=false;
  const visible=()=>new Set(slots.map(x=>x.code).filter(Boolean));
  async function refreshPool(force){
    if(loadingPool) return; loadingPool=true;
    try{
      try{const st=await api('/settings');SET.sides_mode=st.sides_mode;SET.sides_category=st.sides_category;DWELL=Math.min(300,Math.max(5,Number(st.sides_dwell)||30));}catch(e){}
      const sel=cfg();
      if(sel!==poolKey){force=true;}
      if(!force&&pool.length>=PER*2) return;
      const qp={sort:'random',limit:60,image:1}; if(sel!=='any') qp.category=sel;
      const r=await api('/products?'+new URLSearchParams(qp));
      remember(r.items);
      const seen=new Set();
      pool=r.items.filter(p=>p.price>0&&!seen.has(p.code)&&seen.add(p.code));
      if(sel!==poolKey){poolKey=sel; slots.forEach(x=>{x.code='';});}
    }catch(e){} finally{loadingPool=false;}
  }
  function nextItem(){
    const vis=visible(); const i=pool.findIndex(p=>!vis.has(p.code));
    return i<0?null:pool.splice(i,1)[0];
  }
  function swap(slot,instant){
    const p=nextItem(); if(!p){refreshPool(true);return;}
    const put=()=>{slot.el.innerHTML=card(p);slot.code=p.code;slot.el.classList.remove('off');};
    if(instant||reduce()||!slot.code){put();return;}
    slot.el.classList.add('off'); setTimeout(put,650);
  }
  const rnd=(a,b)=>a+Math.random()*(b-a);
  function schedule(slot,first){
    clearTimeout(slot.timer);
    // espera = DWELL con variación de ±20 % para que no cambien todas juntas; la primera tanda se reparte dentro del primer DWELL
    const wait=first?rnd(DWELL*0.3,DWELL*1.2)*1000:DWELL*rnd(0.8,1.2)*1000;
    slot.timer=setTimeout(async()=>{
      // si el cliente tiene el mouse encima de la tarjeta, no se cambia: se reintenta en 3 s
      if(slot.el.matches(':hover')||slot.el.contains(document.activeElement)){slot.timer=setTimeout(()=>schedule(slot,false),3000);slot.el.dataset.held='1';return;}
      if(wide.matches&&!document.hidden){
        if(pool.length<PER*2) await refreshPool(false);
        swap(slot);
      }
      schedule(slot,false);
    },wait);
  }
  async function start(){
    await refreshPool(true);
    slots.forEach(x=>{swap(x,true);});
    slots.forEach(x=>schedule(x,true));
  }
  // si cambia la configuración en el Syncer, se recarga todo (se revisa cada 60 s)
  setInterval(async()=>{ if(document.hidden) return; const before=poolKey; await refreshPool(false); if(poolKey!==before) slots.forEach(x=>swap(x,true)); },60000);
  document.addEventListener('visibilitychange',()=>{ if(!document.hidden&&!pool.length) refreshPool(true); });
  start();
}

/* Header + marquesina fijos arriba: su alto va en --hdr para que filtros y sides queden debajo */
(function(){const tb=document.getElementById('topbar');if(!tb)return;const set=()=>document.documentElement.style.setProperty('--hdr',tb.offsetHeight+'px');set();if(window.ResizeObserver)new ResizeObserver(set).observe(tb);window.addEventListener('resize',set);})();

/* ---------- arranque ---------- */
async function init(){
  applyContact();
  qs('#cats').innerHTML='<p class="empty">Cargando catálogo…</p>';
  try{
    const [s,c]=await Promise.all([api('/settings'),api('/categories')]);
    for(const k in s){ const v=s[k]; SET[k]=v; }
    PAGE=Number(SET.page_size)||24; CATS=c.items; applyContact();
    qs('#ship').innerHTML=`<b>Envío ${fmt(FEE())}</b><span>gratis después de ${fmt(FREE())} de compra</span>`;
    // recuperar los modelos del carrito guardado (descarta los que ya no existen)
    await Promise.all([...new Set(Object.keys(cart).map(kCode))].map(async code=>{try{remember([await api('/products/'+encodeURIComponent(code))]);}catch(e){if(e.status===404) for(const k of Object.keys(cart)) if(kCode(k)===code) delete cart[k];}}));
    // carritos guardados antes de los tamaños: 'código' sin talla pasa a tamaño S si el modelo es por tamaño; talla desconocida pasa a S
    for(const k of Object.keys(cart)){const p=P[kCode(k)]; if(!p) continue; if(kCode(k)===LITHO.code){ if(!kSize(k)) delete cart[k]; continue; } const nk=keyOf(p,sized(p)&&p.sizes.some(z=>z.label===kSize(k))?kSize(k):''); if(nk!==k){cart[nk]=Math.min(99,(cart[nk]||0)+cart[k]); delete cart[k];}}
    // diseños de litofanía guardados en este navegador (fotos, zoom, posición); si una línea perdió el suyo, se quita
    try{(await idb.all()).forEach(d=>{DES[d.id]={thumb:d.thumb,label:d.label};});}catch(e){}
    { const used=new Set(Object.keys(cart).map(kDes)); Object.keys(DES).forEach(id=>{ if(!used.has(id)) dropDesign(id); }); }   // diseños huérfanos
    for(const k of Object.keys(cart)) if(kCode(k)===LITHO.code&&!DES[kDes(k)]){ delete cart[k]; cartNote='Quitamos una litofanía de tu pedido porque este navegador ya no tiene sus fotos. Armala de nuevo.'; }
    save(); renderChips(); renderCart(); requestQuote();
    showModelsHero(); await Promise.all([buildCats(),buildMarquee()]); route(); initSides(); startModelsRefresh();
  }catch(e){
    qs('#cats').innerHTML='<p class="empty">No pudimos cargar el catálogo. <button class="ghost" id="retry" type="button">Reintentar</button></p>';
  }
}
init();
})();

/* ---------- Chat del asistente de IA (POST /api/v1/chat). El historial vive solo en memoria de esta página. ---------- */
(function(){'use strict';
const fab=document.getElementById('chatFab'), panel=document.getElementById('chatPanel'), log=document.getElementById('chatLog');
const form=document.getElementById('chatForm'), input=document.getElementById('chatInput'), send=document.getElementById('chatSend');
if(!fab||!panel||!log||!form) return;
const MAX=500;
const rnd=()=>{try{return crypto.randomUUID().replace(/-/g,'')}catch(e){return Array.from({length:32},()=>Math.floor(Math.random()*16).toString(16)).join('')}};
const sid='s'+rnd().slice(0,32);                 // session id: memory only, new on every page load
let busy=false, started=false, typingEl=null, over=false;
const IMG=/^img\/[A-Za-z0-9._\/-]+\.(webp|jpg|jpeg|png)$/;

function add(cls,text){const d=document.createElement('div');d.className='cm '+cls;d.textContent=text;log.appendChild(d);log.scrollTop=log.scrollHeight;return d;}
function addCards(cards){
  if(!Array.isArray(cards)||!cards.length) return;
  const w=document.createElement('div');w.className='ccards';
  cards.slice(0,4).forEach(c=>{
    if(!c||!IMG.test(c.image||'')||c.image.includes('..')) return;
    const f=document.createElement('figure');f.className='ccard';f.style.margin='0';
    const i=document.createElement('img');i.src=c.image;i.alt=String(c.name||'Modelo');i.width=104;i.height=104;i.loading='lazy';
    const s=document.createElement('span');const b=document.createElement('b');b.textContent=String(c.code||'');s.appendChild(b);s.appendChild(document.createTextNode(String(c.name||'')));
    f.appendChild(i);f.appendChild(s);w.appendChild(f);
  });
  if(w.children.length){log.appendChild(w);log.scrollTop=log.scrollHeight;}
}
function typing(on){
  if(on&&!typingEl){typingEl=document.createElement('div');typingEl.className='cm typing';typingEl.setAttribute('role','status');
    typingEl.innerHTML='<span class="hp">Escribiendo</span><i></i><i></i><i></i>';log.appendChild(typingEl);log.scrollTop=log.scrollHeight;}
  if(!on&&typingEl){typingEl.remove();typingEl=null;}
}
function setBusy(b){busy=b;input.disabled=b||over;send.disabled=b||over;}
function open(){
  panel.hidden=false;fab.hidden=true;fab.setAttribute('aria-expanded','true');
  if(!started){started=true;
    add('bot','¡Hola! Soy el asistente de IA de Vortex 3D. Puedo ayudarte a buscar modelos, cotizar y resolver dudas de pagos, envíos y litofanías. ¿Qué andás buscando?');}
  input.focus();
}
function close(){panel.hidden=true;fab.hidden=false;fab.setAttribute('aria-expanded','false');fab.focus();}

async function ask(text){
  setBusy(true);typing(true);
  try{
    const r=await fetch('/api/v1/chat',{method:'POST',headers:{'Content-Type':'application/json','Accept':'application/json'},body:JSON.stringify({session_id:sid,message:text})});
    let j={};try{j=await r.json()}catch(e){}
    typing(false);
    if(!r.ok){
      add('sys',j.error||'No pude responder en este momento. Probá de nuevo en un rato.');
      if(r.status===429&&/l[ií]mite de mensajes de esta conversaci/i.test(j.error||'')){over=true;}
    }else{
      add('bot',j.reply||'');addCards(j.cards);
      if(j.turns_left===0){over=true;add('sys','Llegamos al límite de mensajes de esta conversación. Para seguir, escribile a Pablo.');}
    }
  }catch(e){typing(false);add('sys','No hay conexión. Revisá tu internet e intentá de nuevo.');}
  setBusy(false);if(!over) input.focus();
}
form.addEventListener('submit',e=>{
  e.preventDefault();if(busy||over) return;
  const t=input.value.replace(/\s+/g,' ').trim();if(!t) return;
  if(t.length>MAX){add('sys','El mensaje es muy largo (máximo '+MAX+' caracteres).');return;}
  input.value='';add('me',t);ask(t);
});
fab.addEventListener('click',open);
document.getElementById('chatClose').addEventListener('click',close);
panel.addEventListener('keydown',e=>{if(e.key==='Escape'){e.stopPropagation();close();}});
})();
