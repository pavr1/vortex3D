/* Header y pestañas de Vortex 3D nube, compartido por las apps.
   Original: archivo shared/vx-header.js del artifact Vortex 3D nube. Cada app tiene una copia
   (las páginas no pueden cargar archivos de otra página). Si cambia, editar el original y volver a copiarlo.
   Uso en la app, justo después de <body>:  <script src="vx-header.js" data-vx-tab="apps"></script>  (data-vx-tab = pestaña marcada)
   Necesita Logo/Logo.jpeg y Logo/Portada2.jpeg en la misma app. */
(function () {
  var HOME = "https://claude.ai/artifact/6JToyjGUcckWgDcWUKnVtd";
  /* Running locally (docker portal on localhost:8000, or an app on its own local port): the tabs go to the LOCAL panel, in the same tab,
     never to the artifact. Only the published artifact keeps the claude.ai link. */
  var LOCAL = /^(localhost|127\.0\.0\.1|\[::1\])$/.test(location.hostname);
  var TARGET = ' target="_blank" rel="noopener"';
  if (LOCAL) { HOME = location.port === "8000" ? "/" : location.protocol + "//" + location.hostname + ":8000/"; TARGET = ""; }
  /* mismas pestañas que la página principal; el id es el #hash que abre esa pestaña allá */
  var TABS = [
    ["directory", "🗂️", "Directorio"],
    ["apps", "🧩", "Aplicaciones"],
    ["catalogo", "📒", "Catálogo"],
    ["precios", "💲", "Precios"],
    ["documentos", "📄", "Documentos"],
    ["respaldos", "🗄️", "Respaldos"]
  ];
  var me = document.currentScript;
  var active = (me && me.getAttribute("data-vx-tab")) || "apps";

  if (!document.querySelector('link[href*="Exo+2"]')) {
    var f = document.createElement("link");
    f.rel = "stylesheet";
    f.href = "https://fonts.googleapis.com/css2?family=Exo+2:wght@800&family=Nunito+Sans:wght@400;600&display=swap";
    document.head.appendChild(f);
  }

  var css =
    "#vx-hdr{all:initial;display:block;position:relative;overflow:hidden;background:#1b1033;color:#fff;font-family:'Nunito Sans','Segoe UI',sans-serif;line-height:1.3}" +
    "#vx-hdr *{box-sizing:border-box}" +
    "#vx-hdr .vxh-cover{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;object-position:center 40%;opacity:.35;pointer-events:none;margin:0;max-width:none;border:0}" +
    "#vx-hdr .vxh-top{position:relative;display:flex;align-items:center;gap:14px;padding:16px 20px 10px}" +
    "#vx-hdr .vxh-brand{display:flex;align-items:center;gap:14px;color:#fff;text-decoration:none}" +
    "#vx-hdr .vxh-logo{width:56px;height:56px;flex:none;border-radius:50%;background:#fff;object-fit:contain;box-shadow:0 4px 18px rgba(0,0,0,.4);margin:0;border:0}" +
    "#vx-hdr .vxh-h{margin:0;font-family:'Exo 2','Segoe UI',sans-serif;font-weight:800;font-size:clamp(24px,4vw,34px);line-height:1.05;color:#fff}" +
    "#vx-hdr .vxh-p{margin:3px 0 0;color:#d9d2f5;font-size:.9rem}" +
    "#vx-hdr .vxh-tabs{position:relative;display:flex;gap:6px;padding:0 16px;overflow-x:auto}" +
    "#vx-hdr .vxh-tabs a{display:flex;align-items:center;gap:7px;color:#cfc4f2;background:transparent;font-family:'Nunito Sans','Segoe UI',sans-serif;font-weight:600;font-size:.88rem;padding:10px 14px 12px;border:0;border-bottom:2px solid transparent;text-decoration:none;white-space:nowrap;flex:none}" +
    "#vx-hdr .vxh-tabs a:hover,#vx-hdr .vxh-tabs a:focus-visible{color:#fff}" +
    "#vx-hdr .vxh-tabs a.vxh-on{color:#fff;border-bottom-color:#25b7c4}" +
    "#vx-hdr .vxh-ic{font-size:1rem;line-height:1}";
  var st = document.createElement("style");
  st.textContent = css;
  document.head.appendChild(st);

  var h = document.createElement("div");
  h.id = "vx-hdr";
  h.setAttribute("role", "banner");
  var tabs = TABS.map(function (t) {
    return '<a href="' + HOME + "#" + t[0] + '"' + TARGET +
      (t[0] === active ? ' class="vxh-on" aria-current="page"' : "") +
      '><span class="vxh-ic">' + t[1] + "</span>" + t[2] + "</a>";
  }).join("");
  h.innerHTML =
    '<img class="vxh-cover" src="Logo/Portada2.jpeg" alt="">' +
    '<div class="vxh-top"><a class="vxh-brand" href="' + HOME + '"' + TARGET + '>' +
    '<img class="vxh-logo" src="Logo/Logo.jpeg" alt="Logo de Vortex 3D" width="56" height="56">' +
    '<div><p class="vxh-h">Vortex 3D</p><p class="vxh-p">Todo el proyecto en la nube</p></div></a></div>' +
    '<nav class="vxh-tabs" aria-label="Secciones de Vortex 3D nube">' + tabs + "</nav>";

  function put() { document.body.insertBefore(h, document.body.firstChild); }
  if (document.body) put(); else document.addEventListener("DOMContentLoaded", put);
})();
