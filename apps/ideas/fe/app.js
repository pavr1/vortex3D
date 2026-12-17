/* Vortex Ideas: pantalla de ideas. Habla con la API en /api/admin/ideas (nginx agrega la clave).
   Una idea: { id, text, status: "pending" | "implemented" | "cancelled", created_at, executed_at, updated_at }.
   Los textos del usuario se muestran siempre con textContent (nunca como HTML). */
"use strict";
(function () {
  var API = "/api/admin/ideas";
  var DRAFT = "vx-idea-borrador";

  var form = document.getElementById("idea-form");
  var ta = document.getElementById("idea-text");
  var addBtn = document.getElementById("idea-add");
  var note = document.getElementById("idea-note");
  var HINT = note.textContent;
  var pendBox = document.getElementById("ideas-pend");

  function say(t) { note.textContent = t; }
  function msg(err) { return err && err.message ? err.message : "error desconocido"; }

  function fmt(iso) {
    if (!iso) return "—";
    var d = new Date(iso);
    if (isNaN(d)) return "—";
    return d.toLocaleString("es-CR", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
  }

  /* ---------- API ---------- */
  function request(method, path, body) {
    var opts = { method: method, cache: "no-store" };
    if (body !== undefined) {
      opts.headers = { "Content-Type": "application/json" };
      opts.body = JSON.stringify(body);
    }
    return fetch(API + path, opts).then(function (res) {
      if (res.status === 204) return null;
      return res.json().catch(function () { return null; }).then(function (data) {
        if (!res.ok) throw new Error((data && data.error) || "Error " + res.status);
        return data;
      });
    });
  }

  /* ---------- borrador local ---------- */
  try { var b = localStorage.getItem(DRAFT); if (b) ta.value = b; } catch (e) {}
  ta.addEventListener("input", function () { try { localStorage.setItem(DRAFT, ta.value); } catch (e) {} });
  ta.addEventListener("keydown", function (e) {
    if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); form.requestSubmit(); }
  });

  /* ---------- agregar ---------- */
  form.addEventListener("submit", function (e) {
    e.preventDefault();
    var text = ta.value.trim();
    if (!text) { say("Escribe la idea primero."); ta.focus(); return; }
    addBtn.disabled = true; say("Guardando…");
    request("POST", "", { text: text }).then(function () {
      ta.value = "";
      try { localStorage.removeItem(DRAFT); } catch (e2) {}
      say("Idea guardada.");
      setTimeout(function () { if (note.textContent === "Idea guardada.") say(HINT); }, 3000);
      return refresh();
    }).catch(function (err) {
      say("No se pudo guardar: " + msg(err));
    }).then(function () {
      addBtn.disabled = false;
      ta.focus();
    });
  });

  /* ---------- cambiar estado / borrar ---------- */
  function cambiar(id, cambios, btn) {
    btn.disabled = true;
    request("PATCH", "/" + id, cambios).then(refresh).catch(function (err) {
      btn.disabled = false;
      say("No se pudo cambiar: " + msg(err));
    });
  }
  function borrar(id, btn) {
    if (btn.dataset.sure !== "1") {
      btn.dataset.sure = "1"; btn.classList.add("sure"); btn.textContent = "¿Borrar?";
      setTimeout(function () {
        if (btn.isConnected) { btn.dataset.sure = ""; btn.classList.remove("sure"); btn.textContent = "🗑️"; }
      }, 4000);
      return;
    }
    btn.disabled = true; btn.textContent = "Borrando…";
    request("DELETE", "/" + id).then(refresh).catch(function (err) {
      btn.disabled = false; btn.textContent = "🗑️";
      say("No se pudo borrar: " + msg(err));
    });
  }

  var ACCIONES = {
    pending: [
      ["ok", "✓", "Implementada", { status: "implemented" }],
      ["", "🚫", "Cancelar", { status: "cancelled" }]
    ],
    implemented: [["", "↩️", "Volver a pendiente", { status: "pending" }]],
    cancelled: [["", "↩️", "Restaurar", { status: "pending" }]]
  };
  var ETQ = { pending: "Pendiente", implemented: "Implementada", cancelled: "Cancelada" };

  /* ---------- pintar ---------- */
  function tabla(items, wrapId, vacio) {
    var wrap = document.getElementById(wrapId);
    wrap.textContent = "";
    if (!items.length) {
      if (vacio) { var d = document.createElement("div"); d.className = "ideas-empty"; d.textContent = vacio; wrap.appendChild(d); }
      return;
    }
    var t = document.createElement("table");
    t.className = "ideas";
    t.innerHTML = '<thead><tr><th>Idea</th><th>Creada</th><th>Ejecutada</th><th>Estado</th><th><span hidden>Acciones</span></th></tr></thead><tbody></tbody>';
    var tb = t.querySelector("tbody");
    items.forEach(function (it) {
      var est = ACCIONES[it.status] ? it.status : "pending";
      var tr = document.createElement("tr");
      tr.innerHTML = '<td class="tx"></td><td class="dt" data-l="Creada"></td><td class="dt" data-l="Ejecutada"></td><td class="st" data-l="Estado"><span class="est"></span></td><td class="ac"><div class="ia"></div></td>';
      tr.querySelector(".tx").textContent = String(it.text || "");
      var dts = tr.querySelectorAll(".dt");
      dts[0].textContent = fmt(it.created_at);
      dts[1].textContent = fmt(it.executed_at);
      var s = tr.querySelector(".est"); s.classList.add(est); s.textContent = ETQ[est];
      var ia = tr.querySelector(".ia");
      ACCIONES[est].forEach(function (a) {
        var btn = document.createElement("button");
        btn.type = "button"; if (a[0]) btn.className = a[0]; btn.textContent = a[1];
        btn.title = a[2]; btn.setAttribute("aria-label", a[2]);
        btn.addEventListener("click", function () { cambiar(it.id, a[3], btn); });
        ia.appendChild(btn);
      });
      var del = document.createElement("button");
      del.type = "button"; del.className = "del"; del.textContent = "🗑️";
      del.title = "Borrar"; del.setAttribute("aria-label", "Borrar");
      del.addEventListener("click", function () { borrar(it.id, del); });
      ia.appendChild(del);
      tb.appendChild(tr);
    });
    wrap.appendChild(t);
  }

  function render(all) {
    /* la API ya las entrega ordenadas por grupo; aquí solo se reparten */
    var pend = all.filter(function (i) { return i.status === "pending"; });
    var impl = all.filter(function (i) { return i.status === "implemented"; });
    var canc = all.filter(function (i) { return i.status === "cancelled"; });
    document.getElementById("n-pend").textContent = pend.length;
    document.getElementById("n-impl").textContent = impl.length;
    document.getElementById("n-canc").textContent = canc.length;
    tabla(pend, "ideas-pend", "No hay ideas pendientes. Escribe la primera arriba.");
    tabla(impl, "ideas-impl", "Todavía no hay ideas implementadas.");
    tabla(canc, "ideas-canc", "");
    document.getElementById("ideas-cx").hidden = !canc.length;
  }

  var loaded = false;
  function showLoadError(err) {
    pendBox.textContent = "";
    var d = document.createElement("div");
    d.className = "ideas-empty";
    d.appendChild(document.createTextNode("No se pudieron cargar las ideas (" + msg(err) + "). "));
    var r = document.createElement("button");
    r.type = "button"; r.className = "btn"; r.textContent = "Reintentar";
    r.addEventListener("click", function () { refresh(); });
    d.appendChild(r);
    pendBox.appendChild(d);
  }

  function refresh() {
    return request("GET", "").then(function (data) {
      loaded = true;
      render((data && data.items) || []);
    }).catch(function (err) {
      /* si ya había una lista en pantalla, se deja y solo se avisa */
      if (!loaded) showLoadError(err); else say("No se pudo actualizar: " + msg(err));
    });
  }

  /* al volver a esta pestaña o ventana se recarga, para ver lo anotado desde otro dispositivo */
  document.addEventListener("visibilitychange", function () { if (!document.hidden) refresh(); });

  refresh();
})();
