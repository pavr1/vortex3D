# App: Merger - Lines tool: straight and curved cuts (requirements v0.2)

Date: 2026-12-21. Location: `apps/merger/index.html` (Paint > Fill, top menu > Líneas). App docs: `apps/merger/docs/`.

## 1. Context

The Merger splits a model into pieces by color. **Fill** paints a zone up to the walls made by lines, and **Lines** draws those walls. v0.1 had a guided line that followed mesh edges; it came out jagged on coarse meshes and "Align" could never make a truly straight cut. It was removed and replaced by this tool.

## 2. Decisions made

- **Líneas** is now its own tool in the top menu (with a ▾ menu), no longer inside Paint (Paint keeps Pincel / Relleno). Three modes: **Libre**, **Recta** and **Curva**.
- Libre: a line that starts or ends on a vertex of another line (green point) continues it exactly, with no break. Choosing **two points on the same finished line** turns the part between them into an editable curve (no extra line): drag the two light-blue handles, then Enter/Terminar applies it (Esc cancels, Ctrl+Z undoes).
- **Default clearance is 0 mm (2026-12-22, Pablo).** Pieces are cut exactly where they were painted and sit face to face with no gap (before: 1 mm total = 0.5 mm per side, which showed as a deep pit around each piece). The field **Holgura total (mm)** still accepts 0 to 3 mm for pieces that must slide in without force. Pegs keep their own 0.2 mm fit clearance. Test (assembled, 3 zones): the pieces tile the model exactly (volumes add up to the original) and sliding a piece out along its direction collides with nothing.
- **Pincel preview (2026-12-22):** hovering the model with the Pincel tool lightens the exact area a click would paint (same highlight as Relleno, same flood rule: neighbours within the brush radius). It follows the mouse, disappears when the mouse leaves the model or the click starts a stroke, and is recomputed when the brush size changes.
- Libre: the line does not need to be closed. The **Aceptar** button (or Enter) generates the line as it is, open or closed; closing near the first point or ending on another line/the border is still automatic when the end is close. A line that starts or ends on a vertex of another line (green point) continues it exactly, with no break. Choosing **two points on the same finished line** turns the part between them into an editable curve (no extra line): drag the two light-blue handles, then Enter/Terminar applies it (Esc cancels, Ctrl+Z undoes).
- Objects and pieces can be selected only in **Seleccionar**; switching to any other tool (except Articular) clears the selection, so the highlight never hides where Paint or Lines work.
- Lines have a 4th mode, **Puntos**: pick Inicio and Fin, then any number of guide points; Aceptar (Enter) cuts one smooth line through them where each guide point shapes the stretch of line nearest to it (not click order). A point can be dragged (the preview regenerates) and right-click deletes it. Lines are drawn pulled slightly toward the camera so they always show on top of the surface.
- Cut accuracy: each piece matches its painted zone and the hole left in the neighbour is only the Holgura (0,5 mm per side). The thin-material hand-over radius is 0.1 mm (it was 0.5 mm and wore borders back ~0.8 mm).
- **Color separation uses straight-walled "slab" cuts (2026-12-22).** The old voxel cut gave a jagged rim and walls that were not parallel, so pieces could not slide in. Now each painted zone gets one **insertion direction d** (the direction that keeps the most painted area facing it; searched over 400 directions plus the mean normal). The piece is the material within the thickness below the surface (measured along d, a bit thicker on inclined surfaces) inside the prism of the painted outline seen along d: its walls are parallel to d (no undercut: it slides in and out along d) and its rim is the painted border. The neighbour gets the same hole grown by the clearance on every side and at the bottom (Holgura total 1 mm = 0.5 mm per side), so the piece sits inside with a constant gap.
- If part of a zone turns away from d (for example a mask that wraps past the widest part of an oval head), that part cannot be a single sliding piece: it is left in the main color and a warning gives the percentage and the advice to cut the zone at the widest part or split it in two. After cutting, the piece is slid out virtually along d and a warning appears if more than 0.5 % of it would collide.
- Measured on test heads: gap 0.5 mm per side at the rim (typical 0.65 mm over the curved surface), 0 overlap sliding out, 1-8 s for 10k-100k triangles (the voxel cut took 19-26 s and made 70k+ triangles for a small piece). A smaller piece nested inside a bigger one (eyes inside a face patch) leaves its hole (piece + clearance) in the bigger piece; before this it was cut with no clearance and the pieces touched (measured gap 0.00 mm, now 0.51 mm typical). Big models (2026-12-22, a 1.5M-triangle model crashed with "table index is out of bounds"): the slab cut only works on a slab of the model around the zone (clipped box along d) and every temporary WASM object is deleted, because WASM memory is not garbage collected and the heap is unusable above 2 GB. Measured on a 1.3M-triangle test head: WASM heap peak 2785 MB -> 1104 MB, 128 s -> 48 s (node); a 1.49M-triangle model runs in Chrome in 59 s. The original crash could not be reproduced with a synthetic model, so errors.log now also records the phase (`fase`) where a cut failed. The crumb filter of the main piece is skipped above 400k triangles. The voxel cut remains as a fallback when the slab cut fails (and can be forced with `opts.cut = 'voxel'`).
- After cutting, the warnings list shows the **measured gap** between each cut piece's rim and the neighbouring piece (typical, 90 %, max, in mm) so the real gap can be read instead of judged by eye.
- Líneas has its **own right-hand panel** (title "Líneas"); nothing about lines remains in the Paint panel.
- **Centrar** button in the top bar: recentres the view on the last point touched on the model (orientation and zoom stay).
- **Libre** is the previous guided line (click along a fold, the route snaps to the fold centre, close near the start, join other lines or the border). Change in v0.2: the route is relaxed as a 3D polyline and cut **through triangles** (same engine as Recta/Curva) instead of using mesh edges as the line, so it is smoother. Not carried over from v0.1: dragging points, Align and Elegir puntos, right-click delete point.
- The line is drawn **on the screen** (what the user sees is what is cut). It is walked triangle by triangle over the visible surface, and every crossed triangle is **split exactly along it** (new vertices on the crossed edges), so the border between two pieces is the line itself, not a zigzag of mesh edges.
- New edges become walls for Fill. Existing walls stay connected when a new line crosses or joins them (the crossed wall edge is split and the vertex is shared).
- Everything can be undone with Ctrl+Z (undo restores geometry and the finished lines).

## 3. How it works

- **Recta**: click start, click end. The second click cuts.
- **Curva** (like Paint's Curve): click start, click end (a straight line shows), then 1st click bends it, 2nd click bends it again (cubic Bezier); the 4th click cuts. Enter cuts with the curve as it is.
- A live orange preview shows exactly what will be cut. Backspace removes the last click, Esc cancels, buttons: Cortar, Quitar último clic, Cancelar, Borrar líneas.
- Start and end snap to a finished line within 12 px (green dot), so lines can be joined. A cut separates only if it ends on another line or on the mesh border; otherwise the status says so.
- The walk stops at the visible silhouette (it never goes to the back faces), at the mesh border, or when it would pass through the same triangle twice.

## 4. Known limits / notes

- Inside one triangle the cut is a straight chord, so the curve is as smooth as the mesh resolution allows. Very curved cuts on very large triangles are approximated.
- Crossing points are kept at least 10% of an edge away from the corners to avoid flat triangles (a cut can deviate up to that much from the exact curve there).
- "Borrar líneas" removes the walls only; the triangles already split stay split.
- Color already painted before cutting is kept (children triangles inherit the color of the triangle they came from).

## 5. Open tasks

- [ ] Optional: edit a curve after the last click (drag its points).
- [ ] Optional: extra interior vertices in big triangles for smoother curves.
- [ ] Optional: close a loop automatically when the end is near the start.
