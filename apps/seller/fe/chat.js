/* Chat con la IA de Vortex 3D: botón siempre visible. Si la IA no responde (sin clave o sin crédito), contesta un mensaje divertido con enlace a WhatsApp. */
(function(){
const WA_NUM='50661033136'; // WhatsApp vigente de la tienda (6103-3136)
const waNum=()=>{try{return String(SET.whatsapp).replace(/\D/g,'')||WA_NUM}catch(e){return WA_NUM}};
const waLink=t=>`https://wa.me/${waNum()}?text=${encodeURIComponent(t||'Hola, vengo del chat de la tienda y necesito ayuda')}`;
const DESCANSO=[
 'Uy, lo siento 😴 mi cerebro de IA está descansando: se quedó sin pilas de tanto imaginar llaveros. Si necesitás ayuda ya mismo, escribile a una persona de carne y hueso por WhatsApp:',
 'Shhh… estoy en modo siesta 🛌 (hasta las IAs se echan un rato). Mientras recargo energías, Pablo te atiende por WhatsApp:',
 'Mi cerebro digital se fue a tomar un cafecito ☕ y no ha vuelto. Para no dejarte esperando, escribinos por WhatsApp:',
 'Estoy recargando filamento mental 🧵 y ahorita no puedo contestar. Un humano de Vortex 3D sí puede, por WhatsApp:'
];
let idx=Math.floor(Math.random()*DESCANSO.length);
const css=`
.vxc-fab{position:fixed;right:18px;bottom:18px;z-index:45;display:flex;align-items:center;gap:10px;padding:8px 16px 8px 8px;border:0;border-radius:999px;background:var(--brand,#5b3fcc);color:var(--brand-ink,#fff);box-shadow:0 8px 28px rgba(40,24,90,.35);font:700 15px var(--f-body,system-ui);cursor:pointer}
.vxc-fab:hover{transform:translateY(-2px)}
.vxc-ai{position:relative;width:38px;height:38px;border-radius:50%;background:linear-gradient(135deg,#1aa5ba,#8f78ff);display:grid;place-items:center;flex:none}
.vxc-ai svg{width:22px;height:22px}
.vxc-tag{position:absolute;right:-6px;top:-6px;background:#fff;color:#5b3fcc;font:900 10px/1 var(--f-display,system-ui);padding:3px 5px;border-radius:8px;box-shadow:0 1px 4px rgba(0,0,0,.3)}
.vxc-fab small{display:block;font-weight:400;font-size:11px;opacity:.85;line-height:1.1}
.vxc-panel{position:fixed;right:18px;bottom:84px;z-index:46;width:min(370px,calc(100vw - 24px));height:min(520px,calc(100vh - 110px));display:none;flex-direction:column;background:var(--card,#fff);color:var(--ink,#1e1535);border:1px solid var(--line,#e2dcf2);border-radius:18px;box-shadow:0 14px 48px rgba(20,10,60,.35);overflow:hidden}
.vxc-panel.open{display:flex}
.vxc-head{display:flex;align-items:center;gap:10px;padding:12px 14px;background:linear-gradient(135deg,#5b3fcc,#1aa5ba);color:#fff}
.vxc-head b{font-family:var(--f-display,system-ui);font-size:15px}.vxc-head small{display:block;opacity:.9;font-size:12px}
.vxc-head button{margin-left:auto;background:transparent;border:0;color:#fff;font-size:22px;cursor:pointer}
.vxc-msgs{flex:1;overflow:auto;padding:12px;display:flex;flex-direction:column;gap:8px;background:var(--bg,#faf9fe)}
.vxc-m{max-width:86%;padding:9px 12px;border-radius:14px;font-size:14.5px;line-height:1.4;white-space:pre-wrap}
.vxc-m.bot{align-self:flex-start;background:var(--soft,#f0ecfa);border-bottom-left-radius:4px}
.vxc-m.me{align-self:flex-end;background:var(--brand,#5b3fcc);color:var(--brand-ink,#fff);border-bottom-right-radius:4px}
.vxc-m a.vxc-wa{display:inline-block;margin-top:8px;padding:8px 14px;border-radius:999px;background:#16a34a;color:#fff;font-weight:700;text-decoration:none}
.vxc-form{display:flex;gap:8px;padding:10px;border-top:1px solid var(--line,#e2dcf2);background:var(--card,#fff)}
.vxc-form input{flex:1;padding:10px 12px;border-radius:999px;border:1px solid var(--line,#e2dcf2);background:var(--bg,#faf9fe);color:inherit;font:inherit}
.vxc-form button{border:0;border-radius:999px;padding:0 16px;background:var(--brand,#5b3fcc);color:var(--brand-ink,#fff);font-weight:700;cursor:pointer}
.vxc-note{font-size:11px;text-align:center;color:var(--muted,#645d7a);padding:0 8px 8px;background:var(--card,#fff)}
@media(max-width:480px){.vxc-fab span.t{display:none}.vxc-fab{padding:8px}.totop{bottom:84px!important}}
@media(prefers-reduced-motion:no-preference){.vxc-fab{transition:transform .15s}}`;
const st=document.createElement('style');st.textContent=css;document.head.appendChild(st);
const spark='<svg viewBox="0 0 24 24" fill="#fff" aria-hidden="true"><path d="M12 2l1.8 5.4L19 9l-5.2 1.6L12 16l-1.8-5.4L5 9l5.2-1.6z"/><path d="M19 14l.9 2.6L22.5 17.5l-2.6.9L19 21l-.9-2.6-2.6-.9 2.6-.9z"/></svg>';
const fab=document.createElement('button');fab.className='vxc-fab';fab.type='button';fab.setAttribute('aria-label','Abrir el chat con la IA de Vortex 3D');
fab.innerHTML=`<span class="vxc-ai">${spark}<span class="vxc-tag">IA</span></span><span class="t">Chat con nuestra IA<small>Asistente virtual</small></span>`;
const p=document.createElement('div');p.className='vxc-panel';p.setAttribute('role','dialog');p.setAttribute('aria-label','Chat con la IA');
p.innerHTML=`<div class="vxc-head"><span class="vxc-ai">${spark}<span class="vxc-tag">IA</span></span><div><b>Asistente IA de Vortex 3D</b><small>Soy una inteligencia artificial, no una persona</small></div><button type="button" aria-label="Cerrar">×</button></div>
<div class="vxc-msgs"></div><form class="vxc-form"><input placeholder="Escribí tu pregunta…" maxlength="500" autocomplete="off"><button>Enviar</button></form>
<div class="vxc-note">🤖 Estás hablando con una IA. Para algo importante, escribinos por WhatsApp.</div>`;
document.body.append(p,fab);
const box=p.querySelector('.vxc-msgs'),inp=p.querySelector('input');
function add(cls,txt,wa){const d=document.createElement('div');d.className='vxc-m '+cls;d.textContent=txt;
 if(wa){const a=document.createElement('a');a.className='vxc-wa';a.href=waLink(wa);a.target='_blank';a.rel='noopener';a.textContent='💬 Escribir por WhatsApp';d.append(document.createElement('br'),a);}
 box.appendChild(d);box.scrollTop=box.scrollHeight;return d;}
add('bot','¡Hola! 👋 Soy el asistente de inteligencia artificial de Vortex 3D. Puedo ayudarte con llaveros, litofanías y pedidos.');
function toggle(o){p.classList.toggle('open',o);if(o)setTimeout(()=>inp.focus(),50);}
fab.addEventListener('click',()=>toggle(!p.classList.contains('open')));
p.querySelector('.vxc-head button').addEventListener('click',()=>toggle(false));
document.addEventListener('keydown',e=>{if(e.key==='Escape')toggle(false)});
p.querySelector('form').addEventListener('submit',async e=>{e.preventDefault();const t=inp.value.trim();if(!t)return;inp.value='';add('me',t);
 const w=add('bot','…');
 try{const r=await fetch('/api/v1/chat',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({message:t})});
  if(!r.ok)throw 0;const j=await r.json();if(!j||!j.reply)throw 0;w.textContent=j.reply;
 }catch(err){w.remove();idx=(idx+1)%DESCANSO.length;add('bot',DESCANSO[idx],t);}
});
})();
