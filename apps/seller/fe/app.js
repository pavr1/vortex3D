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
    ['Hacé tu pedido','Completá tus datos en la página y recibís un código de pedido.'],
    ['Pagá por SINPE Móvil','El adelanto (50 %, o 100 % en llaveros chicos). Mandá el comprobante con tu código.'],
    ['Litofanías: mandá tu foto','Con tu código de pedido, por WhatsApp. Entre más nítida, mejor se ve.'],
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
let cart={}, who='', quote=null, quoteErr=false, placed=null, sending=false;
const F={name:'',phone:'',delivery:'shipping',province:'',canton:'',address:'',notes:'',photo:true};
try{const s=JSON.parse(localStorage.getItem('vx-cart')||'{}');for(const k in s) if(s[k]>0) cart[k]=Math.min(99,s[k]|0);}catch(e){}
try{who=localStorage.getItem('vx-name')||'';F.name=who}catch(e){}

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

function setQty(key,q){ if(q>0) placed=null; if(q<=0) delete cart[key]; else cart[key]=Math.min(q,99); save(); refreshCard(kCode(key)); renderCart(); requestQuote(); }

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
  <div class="body"><h3>${esc(title(p))}</h3>${codeHTML(p.code)}<span class="code">Mínimo ${p.lead_days} días</span>
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b><small>con tu foto</small></div>${act}</div></div></article>`;
  const from=c.from_price&&c.from_price<p.price?`<small>desde ${fmt(c.from_price)} c/u</small>`:'';
  const pr=sz?`<small>desde</small><b class="num">${fmt(p.price)}</b><small>según tamaño</small>`:priced?`<b class="num">${fmt(p.price)}</b>${from}`:`<b style="font-size:15px">A cotizar</b>`;
  return `<article class="card" ${st}><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}">${pic(p)}${p.product_type?`<span class="ttag">${esc(p.product_type)}</span>`:''}</button>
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
    qs('#llTop').hidden=mto||!c.tiers.length; qs('#llTools').hidden=mto; qs('#litoTop').hidden=!mto; qs('#litoSteps').hidden=!mto; qs('#cards').hidden=mto;
    qs('#tiers').innerHTML=tiersHTML(c);
    if(mto){
      qs('#litoNote').innerHTML=`<b class="t">Hecha a pedido con tu foto</b><span>${esc(c.notice||'')} Si la necesitás para una fecha especial, escribinos con tiempo.</span>`;
      document.querySelectorAll('[data-lead]').forEach(e=>e.textContent=`mínimo ${c.lead_days} días`);
      buildGallery(c); renderLito();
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
  <div class="info">${codeHTML(p.code)}<h2>${esc(title(p))}</h2>${p.product_type?`<div class="tagrow"><span>${esc(p.product_type)}</span>${p.tags.map(t=>`<span>${esc(t)}</span>`).join('')}</div>`:''}${swatches(p)}
  ${isMTO(p)?`<ul class="facts">${(p.facts.length?p.facts:[p.description,'Hecha a pedido: mínimo '+p.lead_days+' días']).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>${p.illustrative?'<p class="hint">Imagen ilustrativa: el resultado depende de tu foto.</p>':''}
  <div class="price"><b class="num">${fmt(p.price)}</b><small>Después de pedir, mandanos tu foto con tu código de pedido</small></div>`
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
    ${quote&&quote.made_to_order?`<label class="opt"><input type="checkbox" id="f-photo"${F.photo?' checked':''}> Te mando la foto de la litofanía después de pedir</label>`:''}
    <div class="hp" aria-hidden="true"><label for="f-website">No llenar este campo</label><input type="text" id="f-website" tabindex="-1" autocomplete="off"></div>`;
}
function renderCart(){
  const codes=Object.keys(cart);
  qs('#cartCnt').textContent=count();
  qs('#drawerTitle').textContent=placed?'¡Pedido recibido!':'Mi pedido';
  if(placed){ qs('#lines').innerHTML=''; qs('#df').innerHTML=confirmHTML(placed); return; }
  qs('#lines').innerHTML=codes.length?codes.map(c=>{const p=P[kCode(c)]; if(!p) return '';const l=qLine(c);const zi=kSize(c)?sizeInfo(p,kSize(c)):null;
    return `<div class="line">${p.image?`<img src="${esc(imgSrc(p,240))}" alt="" width="64" height="64" data-ph="m">`:ph0(p)}<div><h3>${esc(l&&kCode(c)===LITHO.code?l.name:p.name)}${zi?` <small>(${esc(zi.label)} ${zi.cm} cm)</small>`:''}</h3>${codeHTML(kCode(c))}<span class="lp num">${l?`${cart[c]} × ${fmt(l.unit)}`:'Calculando…'}</span><span class="lp num">${l?`Subtotal: <b>${fmt(l.total)}</b>`:''}</span><div class="r"><span class="step"><button data-dec="${esc(c)}" aria-label="Quitar uno">−</button><span class="num">${cart[c]}</span><button data-inc="${esc(c)}" aria-label="Agregar uno">+</button></span><button class="rm" data-rm="${esc(c)}">Quitar</button></div></div></div>`}).join('')
    :'<p class="empty">Tu pedido está vacío. Agregá productos del catálogo.</p>';
  if(!codes.length){qs('#df').innerHTML=`<div class="msg">¿Querés algo que no está en el catálogo? <a class="wlink" href="${waLink()}" target="_blank" rel="noopener">Escribinos al ${phoneLabel()}</a>.</div>`;return;}
  if(quoteErr){qs('#df').innerHTML='<div class="warn">No pudimos calcular el precio ahora. Revisá tu conexión e intentá de nuevo.</div>';return;}
  if(!quote){qs('#df').innerHTML='<div class="hint">Calculando precio…</div>';return;}
  const sub=quote.subtotal, falta=quote.missing_for_free_shipping, pct=Math.min(100,sub/FREE()*100), hint=nextTierHint();
  qs('#df').innerHTML=`
    <div class="sum"><span>Subtotal</span><b class="num">${fmt(sub)}</b></div>
    ${hint?`<div class="hint">${esc(hint)}</div>`:''}
    ${quote.made_to_order?`<div class="warn"><b>Litofanía a pedido:</b> es personalizada y tarda mínimo ${quote.lead_days} días. Después de hacer el pedido, mandanos tu foto con tu código de pedido.</div>`:''}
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
    ${o.made_to_order?`<div class="warn"><b>Litofanía:</b> ${o.photo_later?'mandanos tu foto con tu código de pedido, la necesitamos para empezar.':'si todavía no nos mandaste la foto, enviala con tu código de pedido.'} Tarda mínimo ${o.lead_days} días.</div>`:''}
    <div class="policy" style="margin:0"><h3>Condiciones de pago</h3><ul>${PAY.policy(fmt(FREE())).map(x=>`<li>${esc(x)}</li>`).join('')}</ul></div>
    <a class="wlink" href="${waLink(`Hola, hice el pedido ${o.code} y quiero enviar el comprobante.`)}" target="_blank" rel="noopener">Consultas o comprobante por WhatsApp (${phoneLabel()})</a>
    <button class="ghost" id="newOrder" type="button">Hacer otro pedido</button></div>`;
}
async function submitOrder(){
  if(sending) return;
  const err=m=>{const e=qs('#ferr'); e.textContent=m; e.hidden=false; e.scrollIntoView({block:'nearest'});};
  const body={name:F.name,phone:F.phone,delivery:F.delivery,province:F.province,canton:F.canton,address:F.address,notes:F.notes,
    photo_later:!!(quote&&quote.made_to_order&&F.photo),website:(qs('#f-website')||{}).value||'',
    items:Object.entries(cart).map(([k,qty])=>({code:kCode(k),qty,size:kSize(k)}))};
  if(F.name.trim().length<2) return err('Escribí tu nombre completo.');
  if(!/^(?:\+?506)?[\s-]*[1-9]\d{3}[\s-]*\d{4}$/.test(F.phone.trim())) return err('Escribí un teléfono de 8 dígitos, por ejemplo 8844-3317.');
  if(F.delivery==='shipping'&&(!F.province||!F.canton.trim()||!F.address.trim())) return err('Para el envío necesitamos provincia, cantón y dirección con señas.');
  sending=true; renderCart();
  try{
    const o=await api('/orders',{method:'POST',body:JSON.stringify(body)});
    placed=o; cart={}; save(); quote=null; sending=false;
    try{localStorage.setItem('vx-name',F.name)}catch(e){}
    F.notes=''; renderCards(); renderCart(); qs('#drawer').scrollTop=0;
  }catch(e){
    sending=false; renderCart();
    err(e.status===429?'Recibimos muchos pedidos desde tu conexión. Esperá unos minutos o escribinos al '+phoneLabel()+'.':(e.status===422&&e.detail)?e.detail:'No pudimos enviar tu pedido. Revisá tu conexión e intentá de nuevo.');
  }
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
  else if(b.dataset.copy){
    const t=b.textContent, ok2=ok=>{b.textContent=ok?'¡Copiado!':'No se pudo'; setTimeout(()=>{b.textContent=t},1500);};
    try{navigator.clipboard.writeText(b.dataset.copy).then(()=>ok2(true),()=>ok2(false));}catch(err){ok2(false);}
  }
  else if(b.dataset.order){ const c=b.dataset.order; if(!cart[c]) setQty(c,1); if(qs('#dlg').open) qs('#dlg').close(); cartOpen(true); }
  else if(b.id==='newOrder'){ placed=null; renderCart(); }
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
  const k=id.slice(2); if(k==='photo') F.photo=e.target.checked; else if(k in F) F[k]=e.target.value;
});
document.addEventListener('change',e=>{
  if(e.target.name==='f-delivery'){ F.delivery=e.target.value; renderCart(); }
  else if(e.target.id==='f-province') F.province=e.target.value;
});
document.addEventListener('submit',e=>{ if(e.target.id==='orderForm'){ e.preventDefault(); submitOrder(); } });
window.addEventListener('hashchange',route);
if('IntersectionObserver' in window) new IntersectionObserver(es=>{if(es[0].isIntersecting&&cat&&!cat.made_to_order) loadPage(false);},{rootMargin:'600px'}).observe(qs('#more'));


/* ---------- formulario de litofanías: foto, marco, caras y tamaño, con vista previa con luz ---------- */
const LITHO={code:'vtx-02-001',shapes:null};
const LZ={shape:'rect',size:'P',faces:2,orient:'v',qty:1,light:true,zoom:1,ox:0,oy:0,img:null,tone:null,quote:null};
const lzShape=()=>LITHO.shapes.find(s=>s.id===LZ.shape)||LITHO.shapes[0];
const lzKey=()=>{const s=lzShape();return `${s.id}.${LZ.size}.${LZ.faces}`+(s.orient?'.'+LZ.orient:'');};
/* Medidas de la etiqueta ("13 x 18 cm" -> [13,18]; "16 cm" -> [16,16]); la orientación elegida decide cuál es el ancho. */
function lzDims(){
  const s=lzShape(), z=s.sizes.find(x=>x.key===LZ.size)||s.sizes[0];
  const n=(z.label.match(/\d+/g)||['10']).map(Number); let a=n[0],b=n[1]||n[0];
  const w=Math.min(a,b), h=Math.max(a,b);
  return s.orient&&LZ.orient==='h'?[h,w]:[w,h];
}
async function lzLoad(){
  if(LITHO.shapes) return;
  const r=await api('/litho'); LITHO.shapes=r.shapes; LITHO.code=r.code;
}
function renderLito(){
  const box=qs('#litoForm'); if(!box) return;
  if(!LITHO.shapes){box.innerHTML='<p class="empty">Cargando…</p>'; lzLoad().then(renderLito).catch(()=>{box.innerHTML='<p class="empty">No pudimos cargar el formulario. Recargá la página.</p>';}); return;}
  const s=lzShape(); if(!s.sizes.some(z=>z.key===LZ.size)) LZ.size='P';
  box.innerHTML=`<div class="lz">
  <div class="lz-form">
    <fieldset><legend><b>1</b> Subí tu foto</legend>
      <label class="lz-file"><input type="file" id="lzFile" accept="image/*"><span>${LZ.img?'Cambiar foto':'Elegir foto'}</span></label>
      <p class="hint" style="margin:6px 0 0">${LZ.img?'Arrastrá la vista previa para encuadrar y usá el zoom.':'La foto se queda en tu dispositivo: después de pedir nos la mandás por WhatsApp con tu código de pedido. Mientras tanto ves un ejemplo.'}</p>
      ${LZ.img?`<label class="hint lz-zoom">Zoom <input type="range" id="lzZoom" min="1" max="3" step="0.05" value="${LZ.zoom}"></label>`:''}
    </fieldset>
    <fieldset><legend><b>2</b> Elegí el marco</legend>
      <div class="lz-opts" role="group" aria-label="Marco">${LITHO.shapes.map(x=>`<button type="button" class="szb" data-lz-shape="${esc(x.id)}" aria-pressed="${x.id===s.id}"><b>${esc(x.name)}</b></button>`).join('')}</div>
      ${s.orient?`<div class="lz-opts" role="group" aria-label="Orientación" style="margin-top:8px"><button type="button" class="szb" data-lz-orient="v" aria-pressed="${LZ.orient==='v'}"><b>Vertical</b></button><button type="button" class="szb" data-lz-orient="h" aria-pressed="${LZ.orient==='h'}"><b>Horizontal</b></button></div>`:''}
      ${s.id==='tematico'?'<p class="hint" style="margin:6px 0 0">Después de pedir, escribinos qué tema querés para el marco.</p>':''}
    </fieldset>
    <fieldset><legend><b>3</b> Cantidad de caras</legend>
      <div class="lz-opts" role="group" aria-label="Caras">${[2,4].map(n=>`<button type="button" class="szb" data-lz-faces="${n}" aria-pressed="${LZ.faces===n}"><b>${n} caras</b><span>${n===2?'Caja con luz':'Lámpara con luz'}</span></button>`).join('')}</div>
    </fieldset>
    <fieldset><legend><b>4</b> Elegí el tamaño</legend>
      <div class="lz-opts" role="group" aria-label="Tamaño">${s.sizes.map(z=>`<button type="button" class="szb" data-lz-size="${esc(z.key)}" aria-pressed="${z.key===LZ.size}"><b>${esc(z.label)}</b><em class="num">${fmt(s.prices[z.key][LZ.faces/2-1])}</em></button>`).join('')}</div>
    </fieldset>
  </div>
  <div class="lz-side">
    <div class="lz-stage"><canvas id="lzCanvas" width="720" height="460" aria-label="Vista previa de tu litofanía"></canvas></div>
    <label class="lz-light"><input type="checkbox" id="lzLight" ${LZ.light?'checked':''}> Luz encendida</label>
    <p class="hint" style="margin:0">Vista previa aproximada: el resultado real depende de tu foto.</p>
    <div class="lz-total" id="lzTotal"></div>
  </div></div>`;
  lzDraw(); lzQuote();
}
/* ---- vista previa ---- */
function lzPath(c,id,x,y,w,h){
  c.beginPath();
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
function lzSample(){ /* foto de ejemplo cuando todavía no subió la suya */
  const c=document.createElement('canvas'); c.width=480; c.height=480; const g=c.getContext('2d');
  const sky=g.createLinearGradient(0,0,0,480); sky.addColorStop(0,'#2b2f6b'); sky.addColorStop(.55,'#d9806b'); sky.addColorStop(1,'#f3d49a'); g.fillStyle=sky; g.fillRect(0,0,480,480);
  g.fillStyle='#fff3c4'; g.beginPath(); g.arc(330,190,60,0,7); g.fill();
  g.fillStyle='#3a2c4f'; g.beginPath(); g.moveTo(0,480); g.lineTo(0,330); g.lineTo(120,250); g.lineTo(220,350); g.lineTo(330,270); g.lineTo(480,380); g.lineTo(480,480); g.fill();
  g.fillStyle='#1d1530'; g.beginPath(); g.moveTo(0,480); g.lineTo(0,410); g.lineTo(160,370); g.lineTo(300,420); g.lineTo(480,390); g.lineTo(480,480); g.fill();
  return c;
}
let lzSampleImg=null;
/* Foto -> tono de litofanía (luz encendida: cálida y brillante; apagada: blanco con relieve) a la medida de un panel. */
function lzTone(pw,ph){
  const src=LZ.img||(lzSampleImg||(lzSampleImg=lzSample()));
  const c=document.createElement('canvas'); c.width=pw; c.height=ph; const g=c.getContext('2d',{willReadFrequently:true});
  const iw=src.width, ih=src.height, base=Math.max(pw/iw,ph/ih)*LZ.zoom, dw=iw*base, dh=ih*base;
  const mx=Math.max(0,(dw-pw)/2), my=Math.max(0,(dh-ph)/2);
  const ox=Math.max(-1,Math.min(1,LZ.ox)), oy=Math.max(-1,Math.min(1,LZ.oy));
  g.fillStyle='#000'; g.fillRect(0,0,pw,ph);
  g.drawImage(src,(pw-dw)/2+ox*mx,(ph-dh)/2+oy*my,dw,dh);
  const d=g.getImageData(0,0,pw,ph), a=d.data;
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
  const g=cv.getContext('2d'), W=cv.width, H=cv.height, n=LZ.faces, s=lzShape(), [dw,dh]=lzDims();
  const bg=g.createRadialGradient(W/2,H/2,40,W/2,H/2,W*0.7);
  if(LZ.light){bg.addColorStop(0,'#2a2046'); bg.addColorStop(1,'#0d0a1c');} else {bg.addColorStop(0,'#cfc9dd'); bg.addColorStop(1,'#a9a2c0');}
  g.fillStyle=bg; g.fillRect(0,0,W,H);
  const gap=n>2?14:22, pad=34, cellW=(W-pad*2-gap*(n-1))/n, cellH=H-pad*2-26;
  const k=Math.min(cellW/dw,cellH/dh), pw=Math.round(dw*k), ph=Math.round(dh*k);
  const tone=lzTone(pw,ph); LZ.tone={pw,ph,x0:pad+(cellW-pw)/2,y0:pad+(cellH-ph)/2};
  for(let i=0;i<n;i++){
    const x=pad+i*(cellW+gap)+(cellW-pw)/2, y=pad+(cellH-ph)/2;
    g.save();
    if(LZ.light){g.shadowColor='rgba(255,205,120,.85)'; g.shadowBlur=46; g.fillStyle='#ffd88a'; lzPath(g,s.id,x,y,pw,ph); g.fill();}
    else{g.shadowColor='rgba(40,30,70,.35)'; g.shadowBlur=18; g.shadowOffsetY=8; g.fillStyle='#e9e5ee'; lzPath(g,s.id,x,y,pw,ph); g.fill();}
    g.restore(); g.save();
    lzPath(g,s.id,x,y,pw,ph); g.clip(); g.drawImage(tone,x,y);
    if(s.id==='curva'){const sh=g.createLinearGradient(x,0,x+pw,0); sh.addColorStop(0,'rgba(0,0,0,.35)'); sh.addColorStop(.25,'rgba(0,0,0,0)'); sh.addColorStop(.75,'rgba(0,0,0,0)'); sh.addColorStop(1,'rgba(0,0,0,.35)'); g.fillStyle=sh; g.fillRect(x,y,pw,ph);}
    g.restore();
    g.save(); lzPath(g,s.id,x,y,pw,ph); g.lineWidth=s.id==='tematico'?9:5; g.strokeStyle=s.id==='tematico'?'#7a5cf0':(LZ.light?'#f6efe2':'#ffffff'); g.stroke();
    if(s.id==='tematico'){lzPath(g,s.id,x+9,y+9,pw-18,ph-18); g.lineWidth=2; g.strokeStyle='#ffd88a'; g.stroke();}
    g.restore();
  }
  g.fillStyle=LZ.light?'rgba(255,236,200,.85)':'rgba(40,30,70,.7)'; g.font='700 15px system-ui,sans-serif'; g.textAlign='center';
  g.fillText(`${n} caras · ${lzShape().name.toLowerCase()} ${(lzShape().sizes.find(z=>z.key===LZ.size)||{}).label||''}`,W/2,H-16);
}
/* ---- total (lo calcula el servidor) ---- */
let lzTimer=0, lzSeq=0;
function lzQuote(){
  const box=qs('#lzTotal'); if(!box) return;
  const s=lzShape(), p=s.prices[LZ.size][LZ.faces/2-1];
  box.innerHTML=`<div class="sum t"><span>Total a pagar</span><span class="num">${fmt(p*LZ.qty)}</span></div><div class="hint">Calculando envío…</div>`;
  clearTimeout(lzTimer); const my=++lzSeq;
  lzTimer=setTimeout(async()=>{
    let q=null;
    try{q=await api('/quote',{method:'POST',body:JSON.stringify({items:[{code:LITHO.code,qty:LZ.qty,size:lzKey()}]})});}catch(e){}
    if(my!==lzSeq||!qs('#lzTotal')) return; LZ.quote=q;
    const b=qs('#lzTotal'); if(!b) return;
    if(!q){b.innerHTML='<div class="warn">No pudimos calcular el precio ahora. Intentá de nuevo.</div>'; return;}
    const l=q.lines[0];
    b.innerHTML=`<div class="sum"><span>${LZ.qty>1?LZ.qty+' × '+fmt(l.unit):'Litofanía'}</span><b class="num">${fmt(q.subtotal)}</b></div>
      <div class="sum"><span>Envío</span><b class="num">${q.free_shipping?'Gratis':fmt(q.shipping_fee)}</b></div>
      <div class="sum t"><span>Total a pagar</span><span class="num">${fmt(q.total)}</span></div>
      <div class="lz-qty"><span class="step"><button type="button" data-lz-qty="-1" aria-label="Quitar uno">−</button><span class="num">${LZ.qty}</span><button type="button" data-lz-qty="1" aria-label="Agregar uno">+</button></span>
      <button class="add" type="button" data-lz-add style="flex:1;padding:12px 14px">Agregar a mi pedido · ${fmt(q.subtotal)}</button></div>
      <p class="hint" style="margin:8px 0 0">Hecha a pedido: mínimo ${q.lead_days||4} días. Después de pedir, mandanos tu foto con tu código de pedido.</p>`;
  },180);
}
function lzPhoto(file){
  if(!file||!/^image\//.test(file.type)) return;
  const fr=new FileReader();
  fr.onload=()=>{const im=new Image(); im.onload=()=>{
    const k=Math.min(1,900/Math.max(im.width,im.height)), c=document.createElement('canvas'); c.width=Math.round(im.width*k); c.height=Math.round(im.height*k);
    c.getContext('2d').drawImage(im,0,0,c.width,c.height); LZ.img=c; LZ.zoom=1; LZ.ox=0; LZ.oy=0; renderLito();
  }; im.src=fr.result;};
  fr.readAsDataURL(file);
}
(function lzEvents(){
  const root=()=>qs('#litoForm');
  document.addEventListener('click',e=>{
    const b=e.target.closest('button'); if(!b||!root()||!root().contains(b)) return;
    const d=b.dataset;
    if(d.lzShape){LZ.shape=d.lzShape; renderLito();}
    else if(d.lzOrient){LZ.orient=d.lzOrient; renderLito();}
    else if(d.lzFaces){LZ.faces=Number(d.lzFaces); renderLito();}
    else if(d.lzSize){LZ.size=d.lzSize; renderLito();}
    else if(d.lzQty){LZ.qty=Math.max(1,Math.min(20,LZ.qty+Number(d.lzQty))); lzQuote();}
    else if('lzAdd' in d){const k=LITHO.code+'|'+lzKey(); setQty(k,(cart[k]||0)+LZ.qty); cartOpen(true);}
  });
  document.addEventListener('change',e=>{
    if(e.target.id==='lzFile') lzPhoto(e.target.files[0]);
    else if(e.target.id==='lzLight'){LZ.light=e.target.checked; lzDraw();}
  });
  document.addEventListener('input',e=>{ if(e.target.id==='lzZoom'){LZ.zoom=Number(e.target.value); lzDraw();} });
  let drag=null;
  document.addEventListener('pointerdown',e=>{const cv=e.target.closest&&e.target.closest('#lzCanvas'); if(!cv||!LZ.img) return; drag={x:e.clientX,y:e.clientY,ox:LZ.ox,oy:LZ.oy}; cv.setPointerCapture&&cv.setPointerCapture(e.pointerId);});
  document.addEventListener('pointermove',e=>{if(!drag) return; const cv=qs('#lzCanvas'); if(!cv||!LZ.tone) return; const r=cv.getBoundingClientRect(), sc=cv.width/r.width;
    LZ.ox=drag.ox-(e.clientX-drag.x)*sc/(LZ.tone.pw/2); LZ.oy=drag.oy-(e.clientY-drag.y)*sc/(LZ.tone.ph/2); LZ.ox=Math.max(-1,Math.min(1,LZ.ox)); LZ.oy=Math.max(-1,Math.min(1,LZ.oy)); lzDraw();});
  document.addEventListener('pointerup',()=>{drag=null;});
})();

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
  // Cada tarjeta (slot) cambia por su cuenta en un momento aleatorio (40-80 s), con fundido, sin repetir modelos visibles.
  const slots=[];
  [L,R].forEach(side=>{const sd=side.querySelector('.sd');for(let k=0;k<PER;k++){const e=document.createElement('div');e.className='slot off';sd.appendChild(e);slots.push({el:e,code:'',timer:0});}});
  const reduce=()=>window.matchMedia('(prefers-reduced-motion:reduce)').matches;
  let pool=[], poolKey='', loadingPool=false;
  const visible=()=>new Set(slots.map(x=>x.code).filter(Boolean));
  async function refreshPool(force){
    if(loadingPool) return; loadingPool=true;
    try{
      try{const st=await api('/settings');SET.sides_mode=st.sides_mode;SET.sides_category=st.sides_category;}catch(e){}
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
    slot.el.classList.add('off'); setTimeout(put,450);
  }
  const rnd=(a,b)=>a+Math.random()*(b-a);
  function schedule(slot,first){
    clearTimeout(slot.timer);
    slot.timer=setTimeout(async()=>{
      if(wide.matches&&!document.hidden){
        if(pool.length<PER*2) await refreshPool(false);
        swap(slot);
      }
      schedule(slot,false);
    },first?rnd(2000,60000):rnd(40000,80000));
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
    qs('#ship').innerHTML=`<b>Envío gratis</b><span>en compras desde ${fmt(FREE())}</span>`;
    // recuperar los modelos del carrito guardado (descarta los que ya no existen)
    await Promise.all([...new Set(Object.keys(cart).map(kCode))].map(async code=>{try{remember([await api('/products/'+encodeURIComponent(code))]);}catch(e){if(e.status===404) for(const k of Object.keys(cart)) if(kCode(k)===code) delete cart[k];}}));
    // carritos guardados antes de los tamaños: 'código' sin talla pasa a tamaño S si el modelo es por tamaño; talla desconocida pasa a S
    for(const k of Object.keys(cart)){const p=P[kCode(k)]; if(!p) continue; if(kCode(k)===LITHO.code){ if(!kSize(k)) delete cart[k]; continue; } const nk=keyOf(p,sized(p)&&p.sizes.some(z=>z.label===kSize(k))?kSize(k):''); if(nk!==k){cart[nk]=Math.min(99,(cart[nk]||0)+cart[k]); delete cart[k];}}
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
