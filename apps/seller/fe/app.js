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

let SET={whatsapp:'50688443317',free_shipping_min:10000,brand:'Vortex 3D'};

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
const FILTERS=[['todos','Todos',''],['art','Articulados','articulado'],['flex','Flexibles','flexible'],['bebe','Bebé','bebé']];
let filter='todos';
let cart={}, who='', quote=null, quoteErr=false, placed=null, sending=false;
const F={name:'',phone:'',delivery:'shipping',province:'',canton:'',address:'',notes:'',photo:true};
try{const s=JSON.parse(localStorage.getItem('vx-cart')||'{}');for(const k in s) if(s[k]>0) cart[k]=Math.min(99,s[k]|0);}catch(e){}
try{who=localStorage.getItem('vx-name')||'';F.name=who}catch(e){}

const remember=ps=>ps.forEach(p=>{P[p.code]=p;});
const catOf=p=>CATS.find(c=>c.slug===p.category)||{tiers:[],made_to_order:false,lead_days:0,name:''};
const isMTO=p=>!!p.made_to_order;
const title=p=>isMTO(p)?`${p.title||'Litofanía'} ${p.size_label}`.trim():p.name;
const count=()=>Object.values(cart).reduce((a,b)=>a+b,0);
const save=()=>{try{localStorage.setItem('vx-cart',JSON.stringify(cart))}catch(e){}};
const WA=()=>String(SET.whatsapp).replace(/\D/g,'')||'50688443317';
const FREE=()=>Number(SET.free_shipping_min)||10000;
const phoneLabel=()=>{const d=WA().slice(-8);return d.slice(0,4)+'-'+d.slice(4);};
const waLink=text=>`https://wa.me/${WA()}`+(text?`?text=${encodeURIComponent(text)}`:'');
const codeHTML=c=>`<span class="vcode"><b>${esc(c)}</b><button class="copy" type="button" data-copy="${esc(c)}" aria-label="Copiar código ${esc(c)}">Copiar</button></span>`;
function applyContact(){
  document.querySelectorAll('[data-phone]').forEach(e=>e.textContent=phoneLabel());
  document.querySelectorAll('[data-wa]').forEach(e=>e.href=waLink());
  document.querySelectorAll('[data-free]').forEach(e=>e.textContent=fmt(FREE()));
  qs('#howSteps').innerHTML=PAY.steps.map(x=>`<li><b>${esc(x[0])}</b><span>${esc(x[1])}</span></li>`).join('');
  qs('#howPolicy').innerHTML=`<h3>Cómo se paga</h3><p style="margin:0">${esc(PAY.sinpe)}</p><ul>${PAY.policy(fmt(FREE())).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>`;
}

function setQty(code,q){ if(q>0) placed=null; if(q<=0) delete cart[code]; else cart[code]=Math.min(q,99); save(); renderCards(); renderCart(); requestQuote(); }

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
  <div class="body"><h3>${esc(title(p))}</h3>${codeHTML(p.code)}<span class="code">Mínimo ${p.lead_days} días</span>
  <div class="row"><div class="price"><b class="num">${fmt(p.price)}</b><small>con tu foto</small></div>${act}</div></div></article>`;
  const from=c.from_price&&c.from_price<p.price?`<small>desde ${fmt(c.from_price)} c/u</small>`:'';
  return `<article class="card"><button class="ph" data-open="${esc(p.code)}" aria-label="Ver ${esc(p.name)}"><img src="${esc(p.image)}" alt="${esc(p.name)}" loading="lazy" width="600" height="600"></button>
  <div class="body"><h3>${esc(p.name)}</h3>${codeHTML(p.code)}${swatches(p)}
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
  <div class="info">${codeHTML(p.code)}<h2>${esc(title(p))}</h2>${swatches(p)}
  ${isMTO(p)?`<ul class="facts">${(p.facts.length?p.facts:[p.description,'Hecha a pedido: mínimo '+p.lead_days+' días']).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>${p.illustrative?'<p class="hint">Imagen ilustrativa: el resultado depende de tu foto.</p>':''}
  <div class="price"><b class="num">${fmt(p.price)}</b><small>Después de pedir, mandanos tu foto con tu código de pedido</small></div>`
  :`<ul class="facts"><li>${esc(p.description)}</li><li>Acabado limpio, sin pintar a mano</li></ul>
  <div class="price"><b class="num">${fmt(p.price)}</b><small>${esc(tierTxt)}</small></div>`}
  <div class="row">${q?`<span class="step"><button data-dec="${esc(code)}" aria-label="Quitar uno">−</button><span class="num">${q}</span><button data-inc="${esc(code)}" aria-label="Agregar uno">+</button></span>`:`<button class="add" data-order="${esc(code)}">Pedir este modelo</button>`}<button class="ghost" data-close data-cart type="button">Ver mi pedido</button></div>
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

/* ---------- carrito y pedido directo ---------- */
function nextTierHint(){
  const per={}; Object.entries(cart).forEach(([c,q])=>{const p=P[c]; if(p) per[p.category]=(per[p.category]||0)+q;});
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
  qs('#lines').innerHTML=codes.length?codes.map(c=>{const p=P[c]; if(!p) return '';const l=qLine(c);
    return `<div class="line"><img src="${esc(p.image)}" alt="" width="64" height="64"><div><h3>${esc(p.name)}</h3>${codeHTML(c)}<span class="lp num">${l?`${cart[c]} × ${fmt(l.unit)}`:'Calculando…'}</span><span class="lp num">${l?`Subtotal: <b>${fmt(l.total)}</b>`:''}</span><div class="r"><span class="step"><button data-dec="${esc(c)}" aria-label="Quitar uno">−</button><span class="num">${cart[c]}</span><button data-inc="${esc(c)}" aria-label="Agregar uno">+</button></span><button class="rm" data-rm="${esc(c)}">Quitar</button></div></div></div>`}).join('')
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
    <div class="hint ${quote.free_shipping?'ok':''}">${quote.free_shipping?'¡Tu envío es gratis!':'Te faltan '+fmt(falta)+' para envío gratis. Antes de eso, el envío se coordina por Correos de CR.'}</div>
    <div class="sum t"><span>Total</span><span class="num">${fmt(sub)}</span></div>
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
    <div>${lines}<div class="sum t"><span>Total</span><span class="num">${fmt(o.total)}</span></div><p class="hint" style="margin:4px 0 0">${esc(o.shipping_note)}</p></div>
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
    items:Object.entries(cart).map(([code,qty])=>({code,qty}))};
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
  else if(b.dataset.copy){
    const t=b.textContent, ok2=ok=>{b.textContent=ok?'¡Copiado!':'No se pudo'; setTimeout(()=>{b.textContent=t},1500);};
    try{navigator.clipboard.writeText(b.dataset.copy).then(()=>ok2(true),()=>ok2(false));}catch(err){ok2(false);}
  }
  else if(b.dataset.order){ const c=b.dataset.order; if(!cart[c]) setQty(c,1); if(qs('#dlg').open) qs('#dlg').close(); cartOpen(true); }
  else if(b.id==='newOrder'){ placed=null; renderCart(); }
});
qs('#scrim').addEventListener('click',()=>cartOpen(false));
qs('#dlg').addEventListener('click',e=>{if(e.target===qs('#dlg')) qs('#dlg').close();});
document.addEventListener('keydown',e=>{if(e.key==='Escape') cartOpen(false);});
qs('#q').addEventListener('input',reload);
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
    await Promise.all(Object.keys(cart).map(async code=>{try{remember([await api('/products/'+encodeURIComponent(code))]);}catch(e){if(e.status===404) delete cart[code];}}));
    save(); renderChips(); renderCart(); requestQuote();
    await Promise.all([buildCats(),buildMarquee()]); route();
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
