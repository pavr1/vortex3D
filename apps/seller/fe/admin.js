'use strict';
/* Pedidos y archivos de litofanías. La clave se guarda solo en esta pestaña (sessionStorage). */
const $=s=>document.querySelector(s);
const el=(t,props,...kids)=>{const e=document.createElement(t);Object.assign(e,props||{});kids.forEach(k=>e.append(k));return e;};
let TOKEN=''; try{TOKEN=sessionStorage.getItem('vx-admin')||''}catch(e){}
const money=n=>'₡'+Number(n).toLocaleString('en-US');
async function api(path,asBlob){
  const r=await fetch('/api/v1/admin/'+path,{headers:{'X-Admin-Token':TOKEN}});
  if(r.status===401) throw new Error('Clave incorrecta.');
  if(r.status===404) throw new Error('La administración no está activada (falta ADMIN_TOKEN) o no existe.');
  if(r.status===429) throw new Error('Demasiados intentos, esperá un minuto.');
  if(!r.ok) throw new Error('Error '+r.status);
  return asBlob?r.blob():r.json();
}
function save(blob,name){const a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;document.body.append(a);a.click();setTimeout(()=>{URL.revokeObjectURL(a.href);a.remove();},1500);}
const fileUrl=(code,line,name)=>`orders/${encodeURIComponent(code)}/files/${line}/${encodeURIComponent(name)}`;
function faceBox(code,line,crop,all){
  const base=crop.replace('-recorte.png','').replace('-recorte.jpg','');
  const box=el('div',{className:'face'});
  const img=el('img',{alt:base});box.append(img);
  api(fileUrl(code,line,crop),true).then(b=>{img.src=URL.createObjectURL(b);}).catch(()=>{});
  box.append(el('div',{textContent:base.replace(/^cara-/,'Cara ')}));
  all.filter(f=>f.startsWith(base)).forEach(f=>{
    const kind=f.includes('recorte')?'recorte':'original';
    box.append(el('button',{type:'button',textContent:'Descargar '+kind,onclick:async()=>save(await api(fileUrl(code,line,f),true),code+'-'+f)}));
  });
  return box;
}
function render(data){
  const list=$('#list'); list.textContent='';
  if(!data.orders.length){list.append(el('p',{className:'meta',textContent:'Todavía no hay pedidos.'}));return;}
  data.orders.forEach(({order:o,files})=>{
    const card=el('div',{className:'card'});
    const h=el('h2',{textContent:o.code});
    h.append(el('span',{className:'tag '+(o.files_ok?'ok':'warn'),textContent:o.files_ok?'archivos completos':'faltan archivos'}));
    card.append(h);
    card.append(el('div',{className:'meta',textContent:`${new Date(o.created_at).toLocaleString('es-CR')} · ${o.name} · ${o.phone} · ${o.delivery==='pickup'?'Recoge':'Envío: '+[o.province,o.canton,o.address].filter(Boolean).join(', ')} · Subtotal ${money(o.subtotal)} · Adelanto ${money(o.pay_now)}`}));
    if(o.notes) card.append(el('div',{className:'meta',textContent:'Notas: '+o.notes}));
    o.lines.forEach(l=>{
      const ln=el('div',{className:'line'});
      ln.append(el('div',{textContent:`${l.qty} × ${l.name} (${l.code}) · ${money(l.total)}`}));
      if(l.design){
        const dir='linea-'+(l.position+1), fl=(files.find(f=>f.line===dir)||{files:[]}).files;
        if(!fl.length) ln.append(el('div',{className:'meta',textContent:'Todavía no se subieron las fotos de esta litofanía.'}));
        else{
          const faces=el('div',{className:'faces'});
          fl.filter(f=>f.includes('-recorte.')).forEach(c=>faces.append(faceBox(o.code,dir,c,fl)));
          ln.append(faces);
          if(fl.includes('config.json')) ln.append(el('button',{type:'button',textContent:'Descargar config.json',onclick:async()=>save(await api(fileUrl(o.code,dir,'config.json'),true),o.code+'-'+dir+'-config.json')}));
        }
      }
      card.append(ln);
    });
    if(files.length) card.append(el('button',{type:'button',className:'pri',style:'margin-top:10px',textContent:'Descargar todo el pedido (.zip)',onclick:async()=>save(await api(`orders/${encodeURIComponent(o.code)}/zip`,true),o.code+'.zip')}));
    list.append(card);
  });
}
async function load(){
  $('#err').textContent='';
  try{render(await api('orders'));}catch(e){$('#err').textContent=e.message;}
}
$('#login').addEventListener('submit',e=>{e.preventDefault();TOKEN=$('#tok').value.trim();try{sessionStorage.setItem('vx-admin',TOKEN)}catch(err){} $('#tok').value='';load();});
if(TOKEN) load();
