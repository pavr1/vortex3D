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

let SET={whatsapp:'50661033136',free_shipping_min:10000,shipping_fee:4000,brand:'Vortex 3D'};
let CATS=[], cat=null;
const P={};                       // caché de modelos por código
let LIST=[], total=0, loading=false, seq=0, done=false, PAGE=24;
let typeSel='', tagSel='', FACETS={types:[],tags:[]};
const ALL={slug:'',name:'Todo el catálogo',tiers:[],media:[],made_to_order:false,lead_days:0,from_price:0};
const FILTERS=[['todos','Todos',''],['art','Articulados','articulado'],['flex','Flexibles','flexible'],['bebe','Bebé','bebé']];
let filter='todos';
let cart={}, who='', quote=null, quoteErr=false;
try{const s=JSON.parse(localStorage.getItem('vx-cart')||'{}');for(const k in s) if(s[k]>0) cart[k]=Math.min(99,s[k]|0);}catch(e){}
try{who=localStorage.getItem('vx-name')||''}catch(e){}

const remember=ps=>ps.forEach(p=>{P[p.code]=p;});
/* Clave del carrito: 'código' (llaveros, litofanías) o 'código|talla' (modelos por tamaño). */
const kCode=k=>String(k).split('|')[0], kSize=k=>String(k).split('|')[1]||'';
const sized=p=>!!(p&&p.sizes&&p.sizes.length);
const keyOf=(p,size)=>sized(p)?p.code+'|'+(size||p.sizes[0].label):p.code;
const sizeInfo=(p,label)=>sized(p)?(p.sizes.find(z=>z.label===label)||p.sizes[0]):null;
const qtyOf=code=>Object.entries(cart).reduce((a,[k,q])=>a+(kCode(k)===code?q:0),0);
const catOf=p=>CATS.find(c=>c.slug===p.category)||{tiers:[],made_to_order:false,lead_days:0,name:'',from_price:0};
const isMTO=p=>!!p.made_to_order;
const title=p=>isMTO(p)?`${p.title||'Litofanía'} ${p.size_label}`.trim():p.name;
const count=()=>Object.values(cart).reduce((a,b)=>a+b,0);
const save=()=>{try{localStorage.setItem('vx-cart',JSON.stringify(cart))}catch(e){}};
const WA=()=>String(SET.whatsapp).replace(/\D/g,'');
const FREE=()=>Number(SET.free_shipping_min)||10000;
const FEE=()=>Number(SET.shipping_fee)||4000;

function setQty(key,q){ if(q<=0) delete cart[key]; else cart[key]=Math.min(q,99); save(); refreshCard(kCode(key)); renderCart(); requestQuote(); }

/* ---------- cotización (los precios los calcula el servidor) ---------- */
let qTimer=null,qSeq=0;
function requestQuote(){
  clearTimeout(qTimer);
  const items=Object.entries(cart).map(([k,qty])=>{const size=kSize(k);return size?{code:kCode(k),qty,size}:{code:kCode(k),qty};});
  if(!items.length){quote=null;quoteErr=false;qSeq++;renderCart();return;}
  qTimer=setTimeout(async()=>{
    const my=++qSeq;
    try{const q=await api('/quote',{method:'POST',body:JSON.stringify({items})}); if(my===qSeq){quote=q;quoteErr=false;renderCart();}}
    catch(e){ if(my===qSeq){quote=null;quoteErr=true;renderCart();} }
  },150);
}
const qLine=key=>quote&&quote.lines.find(l=>l.code===kCode(key)&&(l.size||'')===kSize(key));

/* ---------- vistas ---------- */
function swatches(p){
  if(!p.colors||!p.colors.length) return '';
  return '<div class="sw" title="Colores">'+p.colors.map(c=>`<i style="background:${esc(c)}"></i>`).join('')+`<em>${p.colors.length} ${p.colors.length>1?'colores':'color'}</em></div>`;
}
function cardHTML(p,i){
  const q=qtyOf(p.code), c=catOf(p), st=`style="--i:${(i||0)%12}"`;
  const priced=p.price>0, sz=sized(p), k0=keyOf(p);
  const act=!priced?`<a class="quote-btn" target="_blank" rel="noopener" href="https://wa.me/${WA()}?text=${encodeURIComponent('Hola, quiero cotizar el modelo '+p.name+' ('+p.code+')')}">Cotizar</a>`
    :sz?`${q?`<span class="inord">${q} en pedido</span>`:''}<button class="add" data-pick="${esc(p.code)}">Agregar</button>`
    :q?`<span class="step"><button data-dec="${esc(p.code)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(p.code)}" aria-label="Agregar uno">+</button></span>`
      :`<button class="add" data-inc="${esc(p.code)}">Agregar</button>`;
  if(isMTO(p)) return `<article class="card lito" ${st}><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p)}<span class="tag">Hecha a pedido</span>${p.illustrative?'<span class="tag2">Imagen ilustrativa</span>':''}</button>
  <div class="body"><h3>${esc(title(p))}</h3><span class="code">${esc(p.code)} · mínimo ${p.lead_days} días</span>
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b><small>con tu foto</small></div>${act}</div></div></article>`;
  const from=c.from_price&&c.from_price<p.price?`<small>desde ${fmt(c.from_price)} c/u</small>`:'';
  const pr=sz?`<small>desde</small><b class="num">${fmt(p.price)}</b><small>según tamaño</small>`:priced?`<b class="num">${fmt(p.price)}</b>${from}`:`<b style="font-size:15px">A cotizar</b>`;
  return `<article class="card" ${st}><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p)}${p.product_type?`<span class="ttag">${esc(p.product_type)}</span>`:''}</button>
  <div class="body"><h3>${esc(p.name)}</h3><span class="code">${esc(p.code)}</span>${swatches(p)}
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
  if(reset){seq++;LIST=[];total=0;done=false;drawn=0;}
  if(loading&&!reset||done) return;
  const my=seq; loading=true; renderCards();
  const sort=qs('#sort').value==='za'?'name_desc':'name';
  const q=new URLSearchParams({limit:cat.made_to_order?100:PAGE,offset:LIST.length,sort});
  if(cat.slug) q.set('category',cat.slug);
  if(typeSel) q.set('type',typeSel);
  if(tagSel) q.set('tag',tagSel);
  const t=searchText(); if(t) q.set('q',t);
  try{
    const r=await api('/products?'+q);
    if(my!==seq) return;
    remember(r.items); LIST=LIST.concat(r.items); total=r.total; done=LIST.length>=total||!r.items.length;
    qs('#err').hidden=true;
  }catch(e){ if(my===seq){qs('#err').hidden=false;done=true;} }
  finally{ if(my===seq){loading=false;renderCards(); setTimeout(()=>{const m=qs('#more'); if(!done&&cat&&!cat.made_to_order&&m.getBoundingClientRect().top<innerHeight+600) loadPage(false);},60);} }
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
  const h=decodeURIComponent(location.hash.replace('#','')); let c=null, term='';
  if(h.startsWith('buscar')){ c=ALL; term=h.slice(7); }
  else c=CATS.find(x=>x.slug===h)||null;
  cat=c; LIST=[]; seq++; drawn=0; typeSel=''; tagSel=''; filter='todos'; FACETS={types:[],tags:[]};
  qs('#viewHome').hidden=!!c; qs('#viewCat').hidden=!c;
  if(c){
    qs('#catTitle').textContent=c===ALL?(term?`Resultados para “${term}”`:'Todo el catálogo'):c.name; qs('#q').value=term;
    const mto=c.made_to_order;
    qs('#llTop').hidden=mto||!c.tiers.length; qs('#llTools').hidden=mto; qs('#litoTop').hidden=!mto; qs('#litoSteps').hidden=!mto;
    qs('#tiers').innerHTML=tiersHTML(c);
    if(mto){
      qs('#litoNote').innerHTML=`<b class="t">Hecha a pedido con tu foto</b><span>${esc(c.notice||'')} Si la necesitás para una fecha especial, escribinos con tiempo.</span>`;
      document.querySelectorAll('[data-lead]').forEach(e=>e.textContent=`mínimo ${c.lead_days} días`);
      buildGallery(c);
    } else {
      api('/facets?'+new URLSearchParams(c.slug?{category:c.slug}:{})).then(f=>{ if(cat===c){FACETS=f; renderChips();} }).catch(()=>{});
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
    const line=c.made_to_order?`Con tu foto · desde <span class="num">${fmt(c.from_price)}</span> · mínimo ${c.lead_days} días`:`${c.count.toLocaleString('en-US')} modelos${c.from_price?` · desde <span class="num">${fmt(c.from_price)}</span>`:''}`;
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
  <div class="info"><span class="code">${esc(p.code)}</span><h2>${esc(title(p))}</h2>${p.product_type?`<div class="tagrow"><span>${esc(p.product_type)}</span>${p.tags.map(t=>`<span>${esc(t)}</span>`).join('')}</div>`:''}${swatches(p)}
  ${isMTO(p)?`<ul class="facts">${(p.facts.length?p.facts:[p.description,'Hecha a pedido: mínimo '+p.lead_days+' días']).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>${p.illustrative?'<p class="hint">Imagen ilustrativa: el resultado depende de tu foto.</p>':''}
  <div class="price"><b class="num">${fmt(p.price)}</b><small>Después de pedir, mandanos tu foto por WhatsApp</small></div>`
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
  <p class="hint" style="margin:10px 0 0">Envío gratis desde ${fmt(FREE())}; si no, ${fmt(FEE())} de envío.</p></div>`;

  d.querySelectorAll('.pk-pic img').forEach(i=>{i.loading='eager'});
}
function openPick(code){
  const p=P[code]; if(!p||!sized(p)) return;
  PK.code=code; PK.size=p.sizes[0].label; PK.qty=1; renderPick();
  const d=qs('#pick'); if(!d.open) d.showModal();
}

/* ---------- carrito ---------- */
function message(){
  const lines=(quote?quote.lines:[]).map(l=>`- ${l.qty} x ${l.name} (${l.code}) = ${fmt(l.total)}`);
  const sub=quote?quote.subtotal:0;
  let m=`Hola ${SET.brand||'Vortex 3D'}, quiero hacer este pedido:\n`+lines.join('\n')+`\n\nTotal: ${fmt(quote?quote.total:sub)}`;
  if(quote) m+=quote.free_shipping?' (envío gratis)':` (subtotal ${fmt(sub)} + envío ${fmt(quote.shipping_fee)})`;
  if(quote&&quote.made_to_order) m+='\n\nLa litofanía es personalizada, te mando la foto por este chat.';
  if(who.trim()) m+='\nMi nombre: '+who.trim();
  return m;
}
function nextTierHint(){
  const per={}; Object.entries(cart).forEach(([c,q])=>{const p=P[kCode(c)]; if(p&&!sized(p)) per[p.category]=(per[p.category]||0)+q;});
  for(const slug in per){const c=CATS.find(x=>x.slug===slug); if(!c||c.tiers.length<2) continue;
    const nx=c.tiers.find(t=>t.min_qty>per[slug]); if(nx) return `${c.name}: con ${nx.min_qty-per[slug]} más, cada uno baja a ${fmt(nx.unit_price)}.`;}
  return '';
}
function renderCart(){
  const codes=Object.keys(cart);
  qs('#cartCnt').textContent=count();
  qs('#lines').innerHTML=codes.length?codes.map(c=>{const p=P[kCode(c)]; if(!p) return '';const l=qLine(c);const zi=kSize(c)?sizeInfo(p,kSize(c)):null;
    return `<div class="line">${p.image?`<img src="${esc(imgSrc(p,240))}" alt="" width="64" height="64" data-ph="m">`:ph0(p)}<div><h3>${esc(p.name)}${zi?` <small>(${esc(zi.label)} ${zi.cm} cm)</small>`:''}</h3><span class="code">${esc(kCode(c))}</span><span class="lp num">${l?`${cart[c]} × ${fmt(l.unit)} = ${fmt(l.total)}`:'Calculando…'}</span><div class="r"><span class="step"><button data-dec="${esc(c)}" aria-label="Quitar uno">−</button><span class="num">${cart[c]}</span><button data-inc="${esc(c)}" aria-label="Agregar uno">+</button></span><button class="rm" data-rm="${esc(c)}">Quitar</button></div></div></div>`}).join('')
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
    <div class="sum"><span>Envío</span><b class="num">${quote.free_shipping?'Gratis':fmt(quote.shipping_fee)}</b></div>
    <div class="hint ${quote.free_shipping?'ok':''}">${quote.free_shipping?'¡Tu envío es gratis!':'Te faltan '+fmt(falta)+' para envío gratis.'}</div>
    <div class="sum t"><span>Total</span><span class="num">${fmt(quote.total)}</span></div>
    <label for="who" class="hint">Tu nombre (opcional)</label><input id="who" value="${esc(who)}" autocomplete="name">
    <a class="wa" id="wa" target="_blank" rel="noopener" href="https://wa.me/${WA()}?text=${encodeURIComponent(message())}">Pedir por WhatsApp</a>
    <button class="ghost" id="copy" type="button">Copiar pedido</button>
    <div class="msg" id="msg">Te respondemos para confirmar el pedido. No se cobra nada en esta página.</div>`;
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
  else if(b.id==='copy'){
    const m=message(); const ok2=ok=>{qs('#msg').textContent=ok?'Pedido copiado. Pegalo en WhatsApp al 6103-3136.':'No se pudo copiar. Usá el botón verde de WhatsApp.';};
    try{navigator.clipboard.writeText(m).then(()=>ok2(true),()=>ok2(false));}catch(err){ok2(false);}
  }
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
document.addEventListener('input',e=>{ if(e.target.id==='who'){ who=e.target.value; try{localStorage.setItem('vx-name',who)}catch(err){} const a=qs('#wa'); if(a) a.href=`https://wa.me/${WA()}?text=${encodeURIComponent(message())}`; }});
window.addEventListener('hashchange',route);
if('IntersectionObserver' in window) new IntersectionObserver(es=>{if(es[0].isIntersecting&&cat&&!cat.made_to_order) loadPage(false);},{rootMargin:'600px'}).observe(qs('#more'));


/* ---------- sides: modelos en los márgenes laterales (pantallas anchas) ---------- */
function initSides(){
  const wide=window.matchMedia('(min-width:1500px)');
  const SEC=25000, PER=3;
  // La categoría de los sides se elige en el Syncer (sides_mode / sides_category en /settings): "any" o el slug de una categoría.
  const cfg=()=>SET.sides_mode==='category'&&SET.sides_category&&CATS.some(c=>c.slug===SET.sides_category)?SET.sides_category:'any';
  const mk=(cls,head)=>{const d=document.createElement('aside');d.className='side '+cls;d.setAttribute('aria-label','Modelos en tendencia');d.innerHTML=head+'<div class="sd"></div>';document.body.appendChild(d);return d;};
  const L=mk('l','<h2>Modelos en tendencia</h2>');
  const R=mk('r','<h2>Modelos en tendencia</h2>');
  const card=p=>`<button class="sc" type="button" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p,240,'loading="lazy" width="240" height="240"')}<span><b>${esc(p.name)}</b><em class="num">${sized(p)?'desde ':''}${fmt(p.price)}</em></span></button>`;
  let busy=false;
  async function load(){
    if(busy||!wide.matches||document.hidden) return; busy=true;
    try{
      try{const st=await api('/settings');SET.sides_mode=st.sides_mode;SET.sides_category=st.sides_category;}catch(e){}
      const sel=cfg(); const qp={sort:'random',limit:PER*2+2,image:1}; if(sel!=='any') qp.category=sel;
      const r=await api('/products?'+new URLSearchParams(qp));
      remember(r.items);
      const seen=new Set(), items=r.items.filter(p=>p.price>0&&!seen.has(p.code)&&seen.add(p.code));
      const parts=[items.slice(0,PER),items.slice(PER,PER*2)];
      const boxes=[L.querySelector('.sd'),R.querySelector('.sd')];
      boxes.forEach(b=>b.classList.add('off'));
      setTimeout(()=>{boxes.forEach((b,i)=>{b.innerHTML=parts[i].map(card).join('');b.classList.remove('off');});},window.matchMedia('(prefers-reduced-motion:reduce)').matches?0:450);
    }catch(e){} finally{busy=false;}
  }
  setInterval(load,SEC);
  wide.addEventListener&&wide.addEventListener('change',load);
  document.addEventListener('visibilitychange',()=>{if(!document.hidden) load();});
  load();
}

/* ---------- arranque ---------- */
async function init(){
  qs('#cats').innerHTML='<p class="empty">Cargando catálogo…</p>';
  try{
    const [s,c]=await Promise.all([api('/settings'),api('/categories')]);
    for(const k in s){ const v=s[k]; SET[k]=v; }
    PAGE=Number(SET.page_size)||24; CATS=c.items;
    qs('#ship').innerHTML=`<b>Envío gratis</b><span>en compras desde ${fmt(FREE())}</span>`;
    // recuperar los modelos del carrito guardado (descarta los que ya no existen)
    await Promise.all([...new Set(Object.keys(cart).map(kCode))].map(async code=>{try{remember([await api('/products/'+encodeURIComponent(code))]);}catch(e){if(e.status===404) for(const k of Object.keys(cart)) if(kCode(k)===code) delete cart[k];}}));
    // carritos guardados antes de los tamaños: 'código' sin talla pasa a tamaño S si el modelo es por tamaño; talla desconocida pasa a S
    for(const k of Object.keys(cart)){const p=P[kCode(k)]; if(!p) continue; const nk=keyOf(p,sized(p)&&p.sizes.some(z=>z.label===kSize(k))?kSize(k):''); if(nk!==k){cart[nk]=Math.min(99,(cart[nk]||0)+cart[k]); delete cart[k];}}
    save(); renderChips(); renderCart(); requestQuote();
    showModelsHero(); await Promise.all([buildCats(),buildMarquee()]); route(); initSides(); startModelsRefresh();
  }catch(e){
    qs('#cats').innerHTML='<p class="empty">No pudimos cargar el catálogo. <button class="ghost" id="retry" type="button">Reintentar</button></p>';
  }
}
init();
})();
