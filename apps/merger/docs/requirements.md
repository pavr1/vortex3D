# App: Merger - guided line tool and line editing (requirements v0.1)

Date: 2026-12-18. Location: `apps/merger/index.html` (Paint > Fill / Line tools). App docs: `apps/merger/docs/`.

## 1. Context

The Merger splits a model into pieces by color. **Fill** paints a zone up to the edges marked by lines, and **Line** (guided line) draws those edges: the user clicks along a crease and the stroke sticks to its center (shortest path over the mesh edges, cheap on creases, like a live-wire). When a line is finished its vertices are smoothed over the surface and it becomes a wall for Fill, so the border between two pieces is the line itself.

## 2. Decisions made

- The user always has the last word. Suggestions (snap to the start point, to another line or to the mesh border) are only help: when the user corrects a point, it goes where the cursor is.
- Lines are vertex paths over the mesh, so a "straight" stretch is as straight as the mesh edges allow; the final smoothing makes it clean.
- Every editing action on a finished line can be undone with Ctrl+Z (the undo entry also restores the list of finished lines).

## 3. Editing a line while it is being drawn

- Click on the surface adds a point at the end (the old snapping still applies here: near the first point it closes the line, near another line or the border it ends there).
- **Drag a point**: it follows the cursor over the surface (nearest vertex under the cursor, no snapping) and the two neighbouring stretches are re-routed live. If the cursor leaves the model, or there is no path, the point keeps its last valid place.
- **Click on the line** (within about 8 px) creates a new point there, which can be dragged right away.
- **Right click on a point** removes it. A plain click on the first point (without dragging) closes the line, as before. Only the left button extends the line.
- Hovering shows a hand (point) or a copy cursor (line) so the user knows what a click will do.

## 4. Picking points and Align

- **"Elegir puntos"** toggles pick mode (it looks pressed while active). In this mode a plain click on a point selects it (blue, at most 2) and never adds points. Shift+click does the same without the toggle.
- **"Alinear"** is enabled with 2 selected points:
  - Line being drawn: everything between the two points is replaced by one straight stretch.
  - Finished line (both points on the same line): the stretch between them is re-routed as straight as possible (cost grows with the distance to the straight 3D line between the points, and other finished lines are avoided), the vertices are smoothed over the surface, and the wall edges are rebuilt. In a closed loop the shorter way round is straightened. Ctrl+Z restores the previous line.

## 5. Dragging a point of a finished line (pick mode)

- Press on a point of a finished line and drag: the stretch of 10 line vertices on each side is re-routed through the cursor, with an orange preview while dragging. On release it is smoothed over the surface and the walls are rebuilt. Ctrl+Z restores the previous line.
- A click without dragging selects the point instead (for Align).
- The two ends of an open line do not move (they are usually on the model border or on another line); the UI says so.
- Outside pick mode, a click near a finished line keeps its old meaning (joining a new line to it).

## 6. Known limits / notes

- Align or drag **before painting colors**: Fill colors already painted against the old line keep the old border.
- The old stretch's vertices stay at the positions they were smoothed to; only the new stretch is smoothed.
- Undo for lines being drawn is by point (Backspace / "Quitar ultimo punto"), not Ctrl+Z.

## 7. Open tasks

- [ ] Optional: keep a straight stretch straight when one of its end points is dragged afterwards (today it is re-routed normally; press Align again).
- [ ] Optional: let the user choose how many vertices around a dragged point of a finished line follow it (today: 10 each side).
